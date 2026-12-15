---
title: Релизы
description: Выпуск Go-программ на GitHub — теги и предрелизы, GoReleaser с разбором конфигурации курса, заметки к релизу, Docker-образы в ghcr.io для amd64 и arm64, воспроизводимая сборка, подтверждение происхождения, Homebrew и проверка до публикации.
---

Релиз Go-программы — это тег, бинарники под все платформы, контрольные суммы, заметки к релизу и, для сервисов, Docker-образ. Руками это долго и легко ошибиться, поэтому всё делает конвейер по тегу. Основы — в уроке [Выпуск релизов](/tools/release/) модуля 6, здесь — полный рабочий вариант.

## Процесс

```bash
git switch main && git pull
git tag -a v0.3.0 -m "v0.3.0"
git push origin v0.3.0          # дальше всё делает GitHub Actions
gh run watch                    # следить за сборкой
gh release view v0.3.0 --web    # посмотреть результат
```

- Тег ставится на коммит, который **уже прошёл CI** в `main`.
- Аннотированный тег (`-a`) хранит автора и дату. GoReleaser работает и с лёгкими тегами.
- Предрелиз `v0.3.0-rc.1` GoReleaser помечает как «Pre-release» (`prerelease: auto`), и `go install ...@latest` его не выберет.

## Конфигурация GoReleaser курса

@include .goreleaser.yaml

Разбор:

- **`before.hooks`** — проверки перед сборкой. Если тесты упали, релиза не будет.
- **`builds`** — две программы, каждая под 6 комбинаций ОС и архитектуры. `CGO_ENABLED=0` даёт статические бинарники, `-trimpath` убирает пути машины сборки, `mod_timestamp` фиксирует время файлов. Вместе это **воспроизводимая сборка**: из одного коммита получаются побайтно одинаковые файлы.
- **`ldflags -X main.version={{ .Version }}`** вшивает версию из тега (см. [урок про версии в бинарнике](/tools/single-binary/#версия-внутри-бинарника)).
- **`archives`** — `tar.gz` для Linux и macOS, `zip` для Windows, с понятными именами `version_0.3.0_linux_arm64.tar.gz`.
- **`checksum`** — `checksums.txt` с SHA-256 всех файлов: пользователь проверяет скачанное через `sha256sum -c`.
- **`changelog.groups`** — заметки к релизу из заголовков коммитов по [Conventional Commits](/github/git-workflow/#conventional-commits): «Новое», «Исправления», «Прочее», а `docs:`, `test:`, `ci:` не попадают.
- **`dockers_v2`** — Docker-образ `dupfind` под `linux/amd64` и `linux/arm64` одним манифестом. Docker сам выберет нужную архитектуру на сервере и на Mac с Apple Silicon.

Образ собирается из **уже готового бинарника**, поэтому Dockerfile минимальный:

@include examples/tools/dupfind/Dockerfile dockerfile

Проверка конфигурации и пробная сборка без публикации:

```bash
goreleaser check                         # синтаксис и устаревшие поля
goreleaser release --snapshot --clean    # всё, кроме публикации, в dist/
goreleaser build --single-target --snapshot  # быстро: только для своей платформы
```

`goreleaser check` важен: поля конфигурации меняются между версиями (например, `brews` заменили на `homebrew_casks`, а `dockers` на `dockers_v2`). С версии 2.16 устаревшие поля приводят к ошибке `check`.

## Workflow релиза

@include .github/workflows/release.yml yaml

- **`fetch-depth: 0`** — без полной истории GoReleaser не найдёт предыдущий тег и не соберёт заметки к релизу.
- **QEMU и Buildx** нужны для сборки образа под `arm64` на `amd64`-машине. Для бинарников они не нужны: Go кросс-компилирует сам.
- **`docker/login-action` с `GITHUB_TOKEN`** — для `ghcr.io` отдельный пароль не нужен, хватает прав `packages: write`. Образ появится на странице репозитория в разделе Packages.
- **SBOM** — GoReleaser с секцией `sboms` кладёт рядом с каждым архивом список всех модулей внутри (SPDX). Его создаёт `syft`, который ставит шаг `anchore/sbom-action/download-syft`. Зачем он нужен — в [уроке про цепочку поставки](/security/supply-chain/#sbom-подпись-и-происхождение).
- **`attest-build-provenance`** создаёт подписанное подтверждение, что файлы собраны этим workflow из этого коммита (формат SLSA). Пользователь проверяет его командой:

```bash
gh attestation verify dupfind_0.3.0_linux_amd64.tar.gz --repo you/go-programming
```

Это защита от подмены: даже если кто-то загрузит в релиз чужой файл, проверка не пройдёт.

## Как пользователи получат программу

| Способ | Что нужно |
|---|---|
| скачать архив со страницы релиза | ничего |
| `go install github.com/you/tool@latest` | установленный Go; работает сразу после тега |
| `brew install you/tap/tool` | секция `homebrew_casks` и репозиторий `homebrew-tap` |
| `docker run ghcr.io/you/dupfind:0.3.0 /data` | секция `dockers_v2` |
| `apt`/`rpm`/`apk` | секция `nfpms` — GoReleaser соберёт `.deb`, `.rpm`, `.apk` |
| `scoop`, `winget` | соответствующие секции GoReleaser |

## Без GoReleaser

Для одного бинарника можно обойтись матрицей и `gh release`:

```yaml
jobs:
  build:
    strategy:
      matrix:
        goos: [linux, darwin, windows]
        goarch: [amd64, arm64]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version-file: go.mod }
      - run: go build -trimpath -ldflags "-s -w" -o "dist/tool-${{ matrix.goos }}-${{ matrix.goarch }}" ./cmd/tool
        env:
          GOOS: ${{ matrix.goos }}
          GOARCH: ${{ matrix.goarch }}
          CGO_ENABLED: "0"
      - uses: actions/upload-artifact@v7
        with:
          name: tool-${{ matrix.goos }}-${{ matrix.goarch }}
          path: dist/
  release:
    needs: build
    runs-on: ubuntu-latest
    permissions: { contents: write }
    steps:
      - uses: actions/download-artifact@v8
        with: { path: dist, merge-multiple: true }
      - run: gh release create "$GITHUB_REF_NAME" dist/* --generate-notes --repo "$GITHUB_REPOSITORY"
        env:
          GH_TOKEN: ${{ github.token }}
```

Это хороший способ понять, что делает GoReleaser. Но архивы, контрольные суммы, образы и Homebrew придётся писать самому.

## Проверьте себя

```quiz
? Зачем в workflow релиза `fetch-depth: 0` у `actions/checkout`?
- чтобы скачать подмодули
+ GoReleaser нужна вся история и прошлые теги, чтобы собрать заметки к релизу
- чтобы ускорить клонирование
- без этого не создаётся тег
> По умолчанию checkout скачивает только один коммит.

? Как пользователю убедиться, что бинарник из релиза собран CI из исходников репозитория, а не подложен вручную?
- сравнить размер файла
+ проверить подтверждение происхождения: `gh attestation verify`
- запустить `go version -m`
- посмотреть дату загрузки
> Контрольные суммы защищают от повреждения при скачивании, а подтверждение происхождения — от подмены файла в релизе.

? Что даёт сочетание `CGO_ENABLED=0`, `-trimpath` и фиксированного `mod_timestamp`?
- меньший размер бинарника
+ воспроизводимую сборку: из одного коммита получаются одинаковые файлы
- поддержку Windows
- ускорение запуска
> Любой может пересобрать коммит и сравнить с файлами релиза.

? Зачем запускать `goreleaser check` в CI или перед тегом?
+ поля конфигурации меняются между версиями, а устаревшие поля приводят к ошибке
- он публикует релиз
- он проверяет тесты
- он создаёт тег
```
