# Go: от основ до AI-платформы

Учебный курс по Go на русском в виде сайта: от синтаксиса до собственной AI-платформы. Каждый модуль заканчивается практикумом — задачи в стиле LeetCode (со ссылками на оригиналы) и решения на Go, покрытые тестами.

## Запуск

```bash
go run ./cmd/site serve          # http://localhost:8080, правки в content/ видны после обновления страницы
go run ./cmd/site build          # статический сайт в public/
go test -race ./problems/...     # проверить все решения
go run ./cmd/check               # упражнения: что решено, что нет
go run ./cmd/site check          # сборка сайта и проверка всех внутренних ссылок
```

## Модули

0. Введение (установка, сильные стороны Go, VS Code) · 1. Основы языка · 2. Конкурентность (горутины, каналы, sync, context) · 3. Библиотеки (net/http, JSON, slog, CLI, тесты, gRPC) · 4. Сеть и веб (TCP/UDP, свой сайт, HTTPS, HTTP/3, WebSocket, балансировщик) · 5. Базы данных (PostgreSQL/pgx, миграции, sqlc, ClickHouse) · 6. Утилиты и один бинарник (кросс-компиляция, embed, работа с ОС, релизы) · 7. Тестирование (табличные тесты, фейки и моки, testing/synctest, интеграционные тесты, golden-файлы, фаззинг) · 8. Дженерики и паттерны (обобщённые методы Go 1.27, структура проекта, чистая архитектура, DI) · 9. Безопасность (пароли, JWT, OAuth2, атаки, секреты, авторизация в сервисах, цепочка поставки и govulncheck) · 10. gRPC и Protobuf (buf, стриминг, interceptors, повторы, балансировка) · 11. Наблюдаемость (slog, Prometheus, OpenTelemetry) · 12. GitHub и CI/CD (Actions, golangci-lint, GoReleaser, Dependabot, деплой) · 13. Docker и Kubernetes · 14. Производительность (бенчмарки, pprof, GC, PGO) · 15. AI на Go (локальная Qwen через Ollama, стриминг, инструменты, RAG, harness агента, MCP) · 16. Итоговый проект — AI-платформа с эталонной реализацией · 17. Подготовка к собеседованию.

В конце каждого урока — вопросы с мгновенной проверкой, а в `exercises/` — 28 упражнений с автопроверкой: `go run ./cmd/check`.

## Структура

| Каталог | Что внутри |
|---|---|
| `content/` | уроки в Markdown; `NN-` в имени задаёт порядок, `_index.md` — страница модуля |
| `problems/` | задачи практикумов: `solution.go` + `solution_test.go` в каждом пакете |
| `examples/` | запускаемые программы: сервис-сокращатель, сетевые серверы (TCP-чат, сайт, HTTPS, WebSocket, балансировщик), утилиты, AI-чат, агент с инструментами, RAG |
| `exercises/` | упражнения с автопроверкой (отдельный модуль): `exercise.go` — заготовка, `exercise_test.go` — тесты, `solution.go` — эталон под тегом `solution` |
| `cmd/site/` | генератор сайта (goldmark + chroma), вопросы ```` ```quiz ```` и карточки `@exercise`, проверка ссылок `site check` |
| `cmd/check/` | запуск упражнений и сохранение прогресса в `.cache/progress.json` (его показывает сайт) |
| `cmd/covergate/` | порог покрытия тестами для CI |
| `.github/`, `.golangci.yml`, `.goreleaser.yaml` | CI, публикация сайта на GitHub Pages, релизы, Dependabot — разбор в модуле 12 |
| `templates/`, `static/` | шаблон страницы, стили, JS (поиск по урокам, отметки «пройдено») |
| `deploy/k8s/`, `Dockerfile`, `docker-compose.yml` | инфраструктура для модулей 5, 13 и 15 |

В Markdown строка `@include путь/к/файлу.go` вставляет файл как блок кода — так решения на сайте всегда совпадают с проверенным тестами кодом.

## Локальная инфраструктура

```bash
docker compose up -d postgres clickhouse
PG_DSN=postgres://app:app@localhost:5432/app?sslmode=disable go test ./problems/databases/repo/
ollama pull qwen3.5:2b && ollama pull qwen3-embedding:0.6b   # локальные модели для examples/ai/*
```
