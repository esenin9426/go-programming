---
title: 10. GitHub и CI/CD
description: Полный цикл Go-проекта на GitHub — ветки и pull request'ы, версии модулей и теги, GitHub Actions, линтеры и покрытие, релизы с GoReleaser и образами в ghcr.io, Dependabot, защита веток, CodeQL, деплой в Kubernetes.
---

# Модуль 10. GitHub и CI/CD для Go

Go и GitHub тесно связаны. Путь модуля — это адрес репозитория (`github.com/you/app`), версия модуля — это git-тег (`v1.2.0`), а `go install github.com/you/tool@latest` скачивает код прямо по тегу. Поэтому то, как вы ведёте репозиторий, напрямую влияет на то, как вашим кодом пользуются.

В этом модуле мы настроим для **репозитория курса** настоящий конвейер: каждый pull request проверяется линтерами, тестами с детектором гонок, порогом покрытия, фаззингом и `govulncheck`; сайт курса публикуется на GitHub Pages; по тегу собираются релизы утилит под 6 платформ и Docker-образ. Все файлы лежат в репозитории и проверены `actionlint`, `golangci-lint` и `goreleaser check`.

## Уроки

| Урок | Темы |
|---|---|
| [Git-процесс и версии модулей](/github/git-workflow/) | ветки и pull request'ы, Conventional Commits, `gh`, теги и SemVer, `v2+` в пути модуля, `retract`, приватные модули |
| [GitHub Actions](/github/actions/) | события, задачи, шаги, матрицы, кэш, сервисы-контейнеры, секреты и права, повторное использование, разбор CI курса |
| [Качество кода в CI](/github/quality/) | `gofmt`, `go vet`, `golangci-lint` v2, тесты и покрытие, фаззинг, `govulncheck`, `go mod tidy -diff`, хуки перед коммитом |
| [Релизы](/github/release/) | GoReleaser, заметки к релизу, образы в `ghcr.io` под amd64 и arm64, подтверждение происхождения, Homebrew |
| [Безопасность репозитория](/github/security/) | правила для веток, CODEOWNERS, Dependabot, поиск секретов, CodeQL, закрепление actions по SHA, опасный `pull_request_target`, OIDC вместо ключей |
| [Деплой](/github/deploy/) | окружения с подтверждением, сборка образа и выкладка в Kubernetes, GitOps с Argo CD, GitHub Pages |
| [Практикум](/github/practice/) | LeetCode 165 и 210, порог покрытия, заметки к релизу из коммитов, настройка CI для своего проекта |

Предыдущие уроки, на которые опирается модуль: [Docker и Kubernetes](/devops/) (модуль 11), [выпуск утилит](/tools/release/) (модуль 6), [секреты](/security/secrets/) (модуль 9).

Версии actions и инструментов в уроках — актуальные на декабрь 2026 года: `actions/checkout@v7`, `actions/setup-go@v7`, `golangci-lint-action@v9` c golangci-lint v2.16, `goreleaser-action@v7` с GoReleaser v2. Dependabot (урок 5) будет предлагать обновления сам.
