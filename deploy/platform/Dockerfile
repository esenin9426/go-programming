# syntax=docker/dockerfile:1
# Один Dockerfile для всех сервисов платформы; какой собрать — аргумент CMD:
#   docker build -f deploy/platform/Dockerfile --build-arg CMD=examples/platform/cmd/gateway -t aiplatform/gateway .
#   docker build -f deploy/platform/Dockerfile --build-arg CMD=examples/grpc/cmd/inferd -t aiplatform/inferd .

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG CMD
ARG VERSION=dev
# Кэш сборки между запусками docker build: пересобираются только изменённые пакеты.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/app ./${CMD}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
