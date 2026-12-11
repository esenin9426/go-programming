---
title: 10. Docker и Kubernetes
description: Контейнеризация Go-сервиса, docker compose, Kubernetes-манифесты, пробы, graceful shutdown, client-go.
---

# Модуль 10. Docker и Kubernetes

Docker и Kubernetes написаны на Go, и Go-сервисы — их «родные» жители: статический бинарник, образ на 10 МБ, старт за миллисекунды.

Сквозной пример модуля — сервис сокращения ссылок из [модуля 3](/libraries/practice/), доведённый до продакшен-качества: [`examples/shortener/main.go`](#сервис-готовый-к-kubernetes).

| Урок | Темы |
|---|---|
| [Docker для Go](/devops/docker/) | multi-stage сборка, distroless, кэш слоёв, compose |
| [Kubernetes](/devops/kubernetes/) | Deployment, Service, пробы, ресурсы, HPA, ConfigMap/Secret |
| [Graceful shutdown и наблюдаемость](/devops/shutdown-observability/) | SIGTERM, drain, метрики Prometheus, OpenTelemetry |
| [client-go и операторы](/devops/client-go/) | программный доступ к API Kubernetes |
| [Практикум](/devops/practice/) | graceful shutdown, пробы, планировщик задач (LeetCode 1834) |

## Почему Go так хорошо живёт в контейнерах

- **Статический бинарник.** При `CGO_ENABLED=0` программа не зависит от системных библиотек: в образ кладётся один файл. Образ на `scratch` или `distroless` весит 10–20 МБ против сотен мегабайт у JVM или Python-образа.
- **Кросс-компиляция одной командой**: `GOOS=linux GOARCH=arm64 go build` на маке собирает бинарник для ARM-сервера. Тулчейн для другой платформы ставить не нужно.
- **Быстрый старт** (миллисекунды) важен для автомасштабирования и rolling-обновлений в Kubernetes.
- **Рантайм должен знать лимиты контейнера.** С Go 1.25 `GOMAXPROCS` по умолчанию учитывает CPU-лимит cgroup. Раньше сервис с лимитом в 2 ядра на 64-ядерной ноде запускал 64 потока и терял время на троттлинг (для старых версий ставили `go.uber.org/automaxprocs`). Лимит памяти рантайм не угадывает: задайте `GOMEMLIMIT` чуть ниже `resources.limits.memory`, тогда GC начнёт работать активнее до того, как контейнер убьют по OOM.
- **Graceful shutdown пишется вручную.** Фреймворка, который сам обработает `SIGTERM`, нет: это делает ваш `main` через `signal.NotifyContext` и `server.Shutdown` (урок [Graceful shutdown](/devops/shutdown-observability/)).

## Docker и Kubernetes в VS Code

Поставьте расширения из `.vscode/extensions.json`:

| Расширение | Что даёт |
|---|---|
| **Container Tools** (`ms-azuretools.vscode-containers`) | подсветка и подсказки для `Dockerfile` и `compose.yml`; панель контейнеров, образов и томов; логи, `exec` в контейнер, правый клик по `docker-compose.yml` → **Compose Up** |
| **Docker DX** (`docker.docker`) | проверки Dockerfile от Docker (best practices, уязвимые базовые образы) |
| **Kubernetes** (`ms-kubernetes-tools.vscode-kubernetes-tools`) | дерево кластера: поды, деплойменты, логи, port-forward, `kubectl apply` из редактора; переключение контекстов (kind/minikube/облако) |
| **YAML** (`redhat.vscode-yaml`) | автодополнение и проверка манифестов по схемам Kubernetes (в настройках курса подключено для `deploy/k8s/*.yaml`) |

Типичный цикл в редакторе:

1. Правка кода → `⇧⌘P` → **Tasks: Run Task** → сборка образа (или **Build Image** правым кликом по `Dockerfile`).
2. Панель **Kubernetes** → кластер → `Deployments/shortener` → **Logs** или **Follow logs**.
3. Правый клик по поду → **Port Forward** → проверка API запросами из [`api.http`](/libraries/net-http/#проверяем-api-из-vs-code-rest-client).
4. **Describe** покажет события пода: `OOMKilled`, проваленные пробы, `ImagePullBackOff`.

### Dev Containers

Расширение **Dev Containers** (`ms-vscode-remote.remote-containers`) открывает весь проект внутри контейнера: нужная версия Go, `kubectl` и доступ к Docker уже установлены, а на хост ничего не ставится. Так у всей команды одинаковое окружение. Конфигурация курса:

@include .devcontainer/devcontainer.json jsonc

`⇧⌘P` → **Dev Containers: Reopen in Container**. Первый запуск соберёт образ, следующие займут секунды.

## Сервис, готовый к Kubernetes

@include examples/shortener/main.go
