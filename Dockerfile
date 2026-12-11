# syntax=docker/dockerfile:1

# ---- Этап сборки: полный Go-тулчейн ----
FROM golang:1.27-alpine AS build
WORKDIR /src
# Сначала только go.mod/go.sum — слой с зависимостями кэшируется,
# пока они не меняются.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO_ENABLED=0 → статический бинарник, который работает в пустом образе.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/shortener ./examples/shortener

# ---- Финальный образ: только бинарник (~10 МБ) ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/shortener /shortener
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/shortener"]
