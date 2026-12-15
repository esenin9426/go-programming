---
title: Практикум: GitHub и CI/CD
description: Compare Version Numbers (LeetCode 165) и SemVer, Course Schedule II (LeetCode 210) как порядок задач CI, порог покрытия по профилю go test, заметки к релизу и следующая версия из Conventional Commits, настройка CI для своего проекта.
---

Решения — в `problems/github/`, проверка: `go test -race ./problems/github/...`. Каждая задача — кусочек того, что делают GitHub Actions, GoReleaser и Codecov. Две из них работают в CI курса по-настоящему: `covergate` проверяет порог покрытия, а `actionlint` и GoReleaser используют те же алгоритмы, что вы напишете.

## Сравнение версий

<span class="badge medium">Medium</span> [LeetCode 165. Compare Version Numbers](https://leetcode.com/problems/compare-version-numbers/) · тема: **разбор строк, SemVer**

Сначала версия для LeetCode: `"1.01"` и `"1.001"` равны, недостающие части считаются нулями. Затем — настоящий SemVer, по которому Go выбирает версии модулей: префикс `v`, предрелиз (`v1.2.0-rc.1` **меньше** `v1.2.0`), сравнение частей предрелиза (числа сравниваются как числа и меньше строк), метаданные сборки `+build` не учитываются. Тест сверяет результат с `golang.org/x/mod/semver` — пакетом, который использует сама команда `go`.

<details>
<summary>Решение</summary>

@include problems/github/compareversion/solution.go

</details>

## Порядок задач CI

<span class="badge medium">Medium</span> [LeetCode 210. Course Schedule II](https://leetcode.com/problems/course-schedule-ii/) · тема: **граф, топологическая сортировка, алгоритм Кана**

В workflow задачи связаны через `needs:`. GitHub должен понять, что запускать сразу, что потом, и отказаться запускать граф с циклом. Функция `Waves` возвращает «волны»: в первой — задачи без зависимостей (идут параллельно), в следующей — те, чьи зависимости выполнены. Для цикла и неизвестной зависимости — ошибка. `FindOrder` — то же в формате LeetCode.

<details>
<summary>Решение</summary>

@include problems/github/jobgraph/solution.go

</details>

## Порог покрытия

<span class="badge medium">Практика</span> · тема: **bufio.Scanner, разбор формата, map, ошибки**

Разберите профиль `go test -coverprofile`: первая строка `mode: set`, дальше строки `файл:начало,конец число_операторов число_выполнений`. Один и тот же блок может встретиться несколько раз (при `-coverpkg` его покрывают тесты разных пакетов): операторы считаются один раз, а блок покрыт, если выполнился хотя бы в одном. Посчитайте общий процент и проценты по пакетам. `Check` возвращает ошибку, если покрытие ниже порога. Тест сравнивает итог с `go tool cover -func` на настоящем профиле.

Утилита-обёртка `cmd/covergate` работает в CI курса (урок [Качество кода](/github/quality/#порог-покрытия)).

<details>
<summary>Решение</summary>

@include problems/github/covergate/solution.go

</details>

## Заметки к релизу из коммитов

<span class="badge medium">Практика</span> · тема: **разбор строк, SemVer, strings.Builder**

На вход — коммиты с момента прошлого тега. Разберите заголовки по [Conventional Commits](/github/git-workflow/#conventional-commits): `тип(область)!: описание` и `BREAKING CHANGE:` в теле. Сгруппируйте в «Несовместимые изменения», «Новое», «Исправления» и «Производительность» (`docs`, `chore`, `test`, `ci`, `refactor` и коммиты не по соглашению в заметки не попадают), выведите Markdown и вычислите следующую версию: несовместимое изменение — major (для `v0` — minor), `feat` — minor, иначе patch.

<details>
<summary>Решение</summary>

@include problems/github/changelog/solution.go

</details>

## Упражнения

Упражнения с автопроверкой из уроков модуля:

@exercise github/workflow

@exercise github/coverage

## CI для своего проекта

<span class="badge hard">Проект</span>

Возьмите свой проект из курса (например, [итоговый проект](/project/) или сервис заметок из [модуля 8](/patterns/clean-architecture/)) и доведите его репозиторий до чек-листа:

1. репозиторий на GitHub, путь модуля совпадает с адресом;
2. `ci.yml`: `golangci-lint`, тесты с `-race` и покрытием, `go mod tidy -diff`, `govulncheck`, PostgreSQL как сервис, если проект с базой;
3. правило для `main`: только через PR, обязательные проверки;
4. `dependabot.yml` для `gomod` и `github-actions`;
5. `release.yml` и `.goreleaser.yaml`: по тегу — бинарники и образ в `ghcr.io`;
6. первый релиз `v0.1.0`, проверка `gh attestation verify`;
7. `actionlint` и `goreleaser check` проходят локально.

За образец берите файлы курса: [`ci.yml`](/github/actions/#разбор-ci-этого-курса), [`release.yml` и `.goreleaser.yaml`](/github/release/).

## Дополнительно

- **Базовый путь для GitHub Pages.** Ссылки в курсе абсолютные (`/basics/`), и на адресе `you.github.io/go-programming/` они ведут в никуда. Добавьте в `cmd/site` флаг `-base /go-programming` и подставляйте его во все внутренние ссылки, стили и скрипты. Проверка — `go run ./cmd/site check` с флагом.
- **Комментарий о покрытии в PR.** Сохраните профиль покрытия `main` артефактом, в PR сравните с ним через функцию из упражнения `github/coverage` и опубликуйте результат комментарием (`gh pr comment`). Подумайте, какие права нужны `GITHUB_TOKEN` и почему это нельзя делать в `pull_request_target` для форков.
- **Проверка матрицы.** Напишите утилиту, которая читает workflow (`gopkg.in/yaml.v3`), раскрывает матрицу функцией из упражнения `github/workflow` и предупреждает, если задач больше 20.
