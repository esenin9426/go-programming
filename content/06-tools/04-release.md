---
title: Выпуск релизов
description: Как распространять Go-утилиту — go install, GoReleaser для сборки под все платформы, GitHub Actions, Homebrew, контрольные суммы, проверка уязвимостей govulncheck.
---

## Способ 1: go install

Если у пользователя установлен Go, достаточно опубликовать код на GitHub и поставить тег версии:

```bash
git tag v1.0.0 && git push origin v1.0.0
# пользователь:
go install github.com/you/mytool@latest     # бинарник окажется в ~/go/bin
```

Модуль загружается через публичный прокси `proxy.golang.org`, контрольные суммы проверяются по `sum.golang.org`. Ничего настраивать не нужно. Минус — у пользователя должен быть Go.

## Способ 2: готовые бинарники через GoReleaser

[GoReleaser](https://goreleaser.com) (написан на Go) по тегу собирает бинарники под все платформы, упаковывает архивы, считает контрольные суммы, публикует релиз на GitHub, пакет Homebrew, пакеты `.deb`/`.rpm` и Docker-образы. Минимальный `.goreleaser.yaml` (названия полей меняются между версиями GoReleaser, сверяйтесь с документацией и командой `goreleaser check`):

```yaml
version: 2
builds:
  - main: ./cmd/mytool
    env: [CGO_ENABLED=0]
    goos: [linux, darwin, windows]
    goarch: [amd64, arm64]
    flags: [-trimpath]
    ldflags: ["-s -w -X main.version={{.Version}}"]
archives:
  - formats: [tar.gz]
    format_overrides:
      - goos: windows
        formats: [zip]
checksum:
  name_template: checksums.txt
homebrew_casks:                     # раньше назывался brews (устарел в GoReleaser v2.10)
  - repository: { owner: you, name: homebrew-tap }
    homepage: https://github.com/you/mytool
```

```bash
goreleaser release --snapshot --clean    # пробная сборка локально, без публикации
```

### GitHub Actions: релиз по тегу

```yaml
# .github/workflows/release.yml
name: release
on:
  push:
    tags: ["v*"]
permissions:
  contents: write
jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with: { fetch-depth: 0 }          # GoReleaser нужна история для changelog
      - uses: actions/setup-go@v7
        with: { go-version-file: go.mod }
      - uses: goreleaser/goreleaser-action@v7
        with: { args: release --clean }
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

Версии actions актуальны на декабрь 2026 года. Подробный разбор workflow, образы в `ghcr.io`, подпись происхождения и автоматические обновления через Dependabot — в [модуле 10](/github/release/).

После `git push --tags` через пару минут на странице релиза лежат архивы для 6 платформ, а пользователи macOS ставят утилиту так: `brew install you/tap/mytool`.

## Безопасность цепочки поставки

- **`govulncheck`** — проверка известных уязвимостей в зависимостях и самом Go. Отличие от других сканеров: он смотрит, **вызывается ли** уязвимая функция в вашем коде, поэтому ложных тревог мало.
  ```bash
  go install golang.org/x/vuln/cmd/govulncheck@latest
  govulncheck ./...
  ```
  Запускайте его в CI на каждый pull request.
- **`go.sum`** фиксирует контрольные суммы зависимостей: подменить код пакета в той же версии нельзя.
- **Минимум зависимостей.** Каждая зависимость — чужой код в вашем бинарнике. Стандартная библиотека Go закрывает большинство задач утилит, и это одна из причин, почему Go-утилиты так надёжны.
- **Воспроизводимая сборка** (`-trimpath`, фиксированная версия Go в `go.mod`) позволяет любому проверить, что бинарник в релизе собран из опубликованного кода.

## Версия Go для сборки

В `go.mod` строка `go 1.27` задаёт минимальную версию языка. С Go 1.21 есть директива `toolchain`: если у разработчика Go старше, нужная версия тулчейна скачается автоматически. Обновлять Go стоит регулярно: каждая версия приносит исправления безопасности в `crypto/tls`, `net/http` и других пакетах, которые попадают в ваш бинарник **только при пересборке**. Статический бинарник — это и плюс, и обязанность: системное обновление библиотек его не исправит.

## Проверьте себя

```quiz
? Что нужно, чтобы пользователи установили утилиту командой `go install github.com/you/tool@latest`?
+ публичный репозиторий с git-тегом версии и пакетом `main`
- загрузить бинарники на GitHub
- зарегистрироваться на pkg.go.dev
- настроить GoReleaser

? Что делает GoReleaser?
+ собирает бинарники под разные ОС и архитектуры
+ создаёт архивы и контрольные суммы
+ публикует релиз с заметками на GitHub
- пишет тесты
```
