---
title: Архитектура платформы
description: Компоненты AI-платформы, потоки данных, API, хранилища и структура Go-репозитория.
---

## Что умеет платформа

1. **LLM-шлюз** — единый OpenAI-совместимый API к разным моделям: локальные Qwen через Ollama или vLLM по умолчанию, облачные провайдеры по желанию. Аутентификация по ключам, лимиты и квоты, повторы, кэш, стриминг.
2. **Базы знаний (RAG)** — загрузка документов, индексирование, поиск и ответы со ссылками на источники.
3. **Агенты** — настраиваемые агенты с инструментами (поиск по базе знаний, HTTP, SQL только на чтение), в том числе через MCP.
4. **Телеметрия и биллинг** — каждый вызов учитывается: токены, стоимость, задержка; дашборды по командам.

## Схема

```text
                        ┌──────────────────────────────────────────┐
   клиенты (CLI, веб,   │              api-gateway (Go)             │
   другие сервисы) ───► │ auth · rate limit · квоты · SSE-стриминг  │
                        └───────┬──────────────┬───────────────┬────┘
                                │              │               │
                     ┌──────────▼───┐   ┌──────▼──────┐  ┌─────▼──────┐
                     │  llm-router  │   │  rag-service │  │ agent-runner│
                     │ провайдеры,  │◄──┤ поиск, ответ │◄─┤ цикл агента,│
                     │ кэш, повторы │   │ с источниками│  │ инструменты │
                     └──────┬───────┘   └──────┬───────┘  └─────┬──────┘
                            │                  │                │
         Ollama/vLLM (Qwen) · облако  ┌───────▼────────┐       │
                                       │ PostgreSQL     │◄──────┘
                                       │ + pgvector     │  (пользователи, ключи,
                                       └───────▲────────┘   документы, чанки)
                     ┌─────────────────┐       │
                     │ indexer (воркер)│───────┘  конвейер: чтение → чанки →
                     └─────────────────┘           эмбеддинги → запись батчами

   все сервисы ──события──► Batcher ──► ClickHouse (llm_requests, MV по часам) ──► дашборды
```

На старте это может быть **один бинарник** (модульный монолит) с пакетами по компонентам — разделить на сервисы проще потом, когда появятся причины. Границы между пакетами — интерфейсы, как в уроках.

Первая граница, которую стоит провести сразу, — между шлюзом и моделью. Генерация медленная, занимает GPU и масштабируется иначе, чем HTTP-слой. Поэтому в [эталонной реализации](/project/reference/) два процесса:

```text
клиент ──HTTP/SSE──► gateway ──gRPC (StreamComplete)──► inferd ──OpenAI API──► Ollama / vLLM
                    ключи, роли,         round_robin по подам,       модель
                    лимиты, учёт         повторы, дедлайны
                       │                         │
                       └──── трейс: один trace_id через оба сервиса (W3C traceparent) ────┘
```

Контракт между ними — [`inference.proto`](/grpc/protobuf/), его совместимость проверяет `buf breaking` в CI.

## Модель данных

PostgreSQL (транзакционные данные):

```sql
CREATE TABLE teams     (id BIGSERIAL PRIMARY KEY, name TEXT UNIQUE NOT NULL, monthly_budget_usd NUMERIC NOT NULL DEFAULT 100);
CREATE TABLE api_keys  (id BIGSERIAL PRIMARY KEY, team_id BIGINT REFERENCES teams, hash BYTEA UNIQUE NOT NULL,
                        roles TEXT[] NOT NULL DEFAULT '{developer}', scopes TEXT[],
                        rpm_limit INT NOT NULL DEFAULT 60, revoked_at TIMESTAMPTZ);
CREATE TABLE knowledge_bases (id BIGSERIAL PRIMARY KEY, team_id BIGINT REFERENCES teams, name TEXT NOT NULL);
CREATE TABLE documents (id BIGSERIAL PRIMARY KEY, kb_id BIGINT REFERENCES knowledge_bases, source TEXT, sha256 BYTEA,
                        status TEXT NOT NULL DEFAULT 'pending', created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE chunks    (id BIGSERIAL PRIMARY KEY, document_id BIGINT REFERENCES documents ON DELETE CASCADE,
                        ord INT, body TEXT NOT NULL, embedding vector(768) NOT NULL);
CREATE INDEX ON chunks USING hnsw (embedding vector_cosine_ops);
```

Ключи API храним только в виде хэша (`sha256`), показываем пользователю один раз. Роли и области ключа проверяет пакет [`authz`](/security/authorization/), а все запросы к таблицам с данными команд фильтруются по `team_id` — чужие данные выглядят как несуществующие (404, а не 403).

ClickHouse (аналитика) — таблица `llm_requests` и материализованное представление по часам из [урока про ClickHouse](/databases/clickhouse/#материализованные-представления).

## API

```text
POST /v1/chat                      {model, messages, stream}       → ответ или SSE-стрим     ✓ эталон
POST /v1/kb                        {name}                          → база знаний
POST /v1/kb/{id}/documents         multipart или {url}             → 202, индексирование в фоне
POST /v1/kb/{id}/ask               {question, k}                   → {answer, sources[]}
POST /v1/agents/{name}/run         {input}                         → SSE: шаги, вызовы инструментов, ответ
GET  /v1/usage?from=&to=&group=team                                → данные из ClickHouse    ✓ эталон (в памяти)
GET  /livez /readyz /metrics                                                                 ✓ эталон
```

## Структура репозитория

```text
aiplatform/
├── proto/               # контракты gRPC (buf lint, buf breaking в CI)
├── cmd/
│   ├── platform/        # HTTP API (всё в одном процессе на старте)
│   ├── inferd/          # сервис инференса за gRPC
│   ├── indexer/         # фоновый воркер индексирования
│   └── mcp/             # MCP-сервер поверх баз знаний
├── internal/
│   ├── config/          # env-конфигурация
│   ├── httpapi/         # обработчики, middleware (auth, ratelimit, logging)
│   ├── authz/           # роли, области ключей, изоляция команд
│   ├── llm/             # клиент OpenAI-совместимого API (Ollama, vLLM, облако) + fake
│   ├── rag/             # chunker, embedder, store (pgvector), answer
│   ├── agent/           # цикл агента, реестр инструментов
│   ├── usage/           # Batcher → ClickHouse, запросы отчётов
│   ├── store/           # PostgreSQL: sqlc-генерация
│   └── platform/        # сборка зависимостей (wiring), graceful shutdown
├── migrations/          # goose
├── deploy/              # Dockerfile, compose, k8s (kustomize)
├── .github/workflows/   # CI, релиз, ежедневный govulncheck (модуль 12)
└── evals/               # наборы для оценки качества RAG и агентов
```

## Откуда берутся детали

| Компонент | Урок / задача курса | В эталонной реализации |
|---|---|---|
| конфиг, логи | [JSON, логи, конфигурация](/libraries/json-slog-config/), [логи в продакшене](/observability/logging/) | `obs.NewLogger`: JSON, `trace_id`, скрытие секретов |
| HTTP API, middleware, SSE | [HTTP-сервер](/libraries/net-http/), [стриминг](/ai/streaming-tools/) | `gateway`: маршруты, SSE поверх gRPC-стрима |
| ключи API | [API-ключи](/security/oauth/#api-ключи) | `keys`: только хэш, префикс `sk_live_` |
| роли и области ключей | [авторизация в сервисах](/security/authorization/) | `authz.Default`, `Require` на каждом маршруте |
| лимиты по ключу | [Rate limiter](/concurrency/practice/#rate-limiter) | `ratelimit`: token bucket, `Retry-After` |
| связь сервисов | [gRPC и Protobuf](/grpc/) | `inference.proto`, `inferd`, повторы, `round_robin` |
| модели | [LLM API из Go](/ai/llm-api/) | `inference.LLM` поверх OpenAI-совместимого API |
| кэш ответов | [LRU Cache](/basics/practice/#lru-cache) | этап 5 |
| индексирование, RAG | [Pipeline](/concurrency/patterns/#pipeline-конвейер), [эмбеддинги и RAG](/ai/embeddings-rag/) | этап 3 |
| хранение | [pgx](/databases/postgres-pgx/), [миграции и sqlc](/databases/migrations-sqlc/) | этап 2: ключи из файла → таблица `api_keys` |
| телеметрия расходов | [Батчер для ClickHouse](/databases/practice/#пакетная-запись-событий-в-clickhouse) | `usage` в памяти → ClickHouse на этапе 2 |
| метрики и трейсы | [метрики](/observability/metrics/), [трейсинг](/observability/tracing/) | RED по маршрутам, токены, один трейс шлюз → inferd |
| тесты | [модуль 7](/testing/) | bufconn, httptest, фальшивые часы лимитера |
| деплой | [Docker](/devops/docker/), [Kubernetes](/devops/kubernetes/), [CI/CD](/github/) | `deploy/platform`: образы, compose, kustomize |
