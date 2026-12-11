---
title: Docker для Go
description: Multi-stage Dockerfile, distroless и scratch, кэширование зависимостей, кросс-компиляция, docker compose для локальной инфраструктуры.
---

## Multi-stage Dockerfile

Сборочный образ с компилятором весит сотни мегабайт; итоговому нужен только бинарник.

@include Dockerfile dockerfile

```bash
docker build -t shortener:dev .
docker run --rm -p 8081:8080 shortener:dev
curl -X POST localhost:8081/api/links -d '{"url":"https://go.dev"}'
docker image ls shortener   # ~10 МБ
```

Ключевые решения:

- **`COPY go.mod go.sum` + `go mod download` отдельным слоем** — при изменении кода зависимости не скачиваются заново.
- **`CGO_ENABLED=0`** — статический бинарник без зависимости от libc. Нужен для `scratch`/`distroless/static`.
- **`-trimpath -ldflags="-s -w"`** — без локальных путей и отладочной информации, бинарник меньше.
- **`distroless/static:nonroot`** — нет shell и пакетного менеджера (меньше поверхность атаки), но есть CA-сертификаты и часовые пояса. `scratch` ещё меньше, но сертификаты для HTTPS-вызовов (к LLM API!) придётся копировать самим.
- **Пользователь не root.**

Ускорение сборки с кэшем BuildKit:

```dockerfile
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o /out/app ./cmd/app
```

## Кросс-компиляция

Go компилирует под любую платформу без эмуляции:

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o app-linux-arm64 ./examples/shortener
docker buildx build --platform linux/amd64,linux/arm64 -t registry/app:1.0 --push .
```

В Dockerfile для multi-arch используйте `FROM --platform=$BUILDPLATFORM golang:...` и `GOOS=$TARGETOS GOARCH=$TARGETARCH` — компиляция пойдёт нативно, без QEMU.

Версию и коммит удобно вшивать при сборке: `-ldflags "-X main.version=$(git describe --tags)"`, а Go сам добавляет VCS-информацию, доступную через `debug.ReadBuildInfo()`.

## docker compose: локальная инфраструктура

@include docker-compose.yml yaml

```bash
docker compose up -d          # всё
docker compose logs -f shortener
docker compose down           # остановить (данные в volumes сохраняются)
docker compose down -v        # и удалить данные
```

`depends_on` с `condition: service_healthy` ждёт, пока Postgres начнёт принимать соединения. Но сервис всё равно должен уметь **повторять подключение** — в Kubernetes порядок старта не гарантирован.

## Работа с Docker из Go

Docker API доступен через SDK `github.com/docker/docker/client` (или новый модуль `github.com/moby/moby/client`) — так устроены CI-системы и testcontainers. Пример: запуск кода, сгенерированного LLM, в изолированном контейнере без сети — классический «песочница-инструмент» для AI-агента:

```go
cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
resp, err := cli.ContainerCreate(ctx, &container.Config{
	Image: "golang:1.27-alpine",
	Cmd:   []string{"go", "run", "/code/main.go"},
}, &container.HostConfig{
	NetworkMode: "none",                       // без сети
	Resources:   container.Resources{Memory: 256 << 20, NanoCPUs: 1e9},
	AutoRemove:  true,
}, nil, nil, "")
```

## Проверьте себя

```quiz
? Зачем многоэтапный (multi-stage) Dockerfile для Go?
+ собираем в образе с Go, а в итоговый образ кладём только бинарник: десятки МБ вместо сотен
- так быстрее работает программа
- Go без этого не собирается в Docker
- для поддержки Windows

? Что может сломаться у Go-программы в образе `scratch`?
+ HTTPS-запросы: нет корневых сертификатов
+ `time.LoadLocation("Europe/Moscow")`: нет базы часовых поясов
- запуск горутин
- вывод в stdout
> `distroless/static` уже содержит сертификаты и tzdata. Часовые пояса можно встроить импортом `time/tzdata`.

? Как ускорить пересборку образа, когда меняется только код?
+ сначала скопировать `go.mod` и `go.sum` и выполнить `go mod download`, потом копировать код
- копировать всё одной командой `COPY . .`
- отключить кэш Docker
- собирать без `go.sum`
> Слой с зависимостями переиспользуется, пока не изменился `go.sum`.
```
