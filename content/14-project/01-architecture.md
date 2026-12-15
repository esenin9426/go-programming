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

## Модель данных

PostgreSQL (транзакционные данные):

```sql
CREATE TABLE teams     (id BIGSERIAL PRIMARY KEY, name TEXT UNIQUE NOT NULL, monthly_budget_usd NUMERIC NOT NULL DEFAULT 100);
CREATE TABLE api_keys  (id BIGSERIAL PRIMARY KEY, team_id BIGINT REFERENCES teams, hash BYTEA UNIQUE NOT NULL,
                        rpm_limit INT NOT NULL DEFAULT 60, revoked_at TIMESTAMPTZ);
CREATE TABLE knowledge_bases (id BIGSERIAL PRIMARY KEY, team_id BIGINT REFERENCES teams, name TEXT NOT NULL);
CREATE TABLE documents (id BIGSERIAL PRIMARY KEY, kb_id BIGINT REFERENCES knowledge_bases, source TEXT, sha256 BYTEA,
                        status TEXT NOT NULL DEFAULT 'pending', created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE chunks    (id BIGSERIAL PRIMARY KEY, document_id BIGINT REFERENCES documents ON DELETE CASCADE,
                        ord INT, body TEXT NOT NULL, embedding vector(768) NOT NULL);
CREATE INDEX ON chunks USING hnsw (embedding vector_cosine_ops);
```

Ключи API храним только в виде хэша (`sha256`), показываем пользователю один раз.

ClickHouse (аналитика) — таблица `llm_requests` и материализованное представление по часам из [урока про ClickHouse](/databases/clickhouse/#материализованные-представления).

## API

```text
POST /v1/chat                      {model, messages, stream}       → ответ или SSE-стрим
POST /v1/kb                        {name}                          → база знаний
POST /v1/kb/{id}/documents         multipart или {url}             → 202, индексирование в фоне
POST /v1/kb/{id}/ask               {question, k}                   → {answer, sources[]}
POST /v1/agents/{name}/run         {input}                         → SSE: шаги, вызовы инструментов, ответ
GET  /v1/usage?from=&to=&group=team                                → данные из ClickHouse
GET  /livez /readyz /metrics
```

## Структура репозитория

```text
aiplatform/
├── cmd/
│   ├── platform/        # HTTP API (всё в одном процессе на старте)
│   ├── indexer/         # фоновый воркер индексирования
│   └── mcp/             # MCP-сервер поверх баз знаний
├── internal/
│   ├── config/          # env-конфигурация
│   ├── httpapi/         # обработчики, middleware (auth, ratelimit, logging)
│   ├── llm/             # клиент OpenAI-совместимого API (Ollama, vLLM, облако) + fake
│   ├── rag/             # chunker, embedder, store (pgvector), answer
│   ├── agent/           # цикл агента, реестр инструментов
│   ├── usage/           # Batcher → ClickHouse, запросы отчётов
│   ├── store/           # PostgreSQL: sqlc-генерация
│   └── platform/        # сборка зависимостей (wiring), graceful shutdown
├── migrations/          # goose
├── deploy/              # Dockerfile, compose, k8s (kustomize)
└── evals/               # наборы для оценки качества RAG и агентов
```

## Откуда берутся детали

| Компонент | Урок / задача курса |
|---|---|
| конфиг, логи | [JSON, логи, конфигурация](/libraries/json-slog-config/) |
| HTTP API, middleware, SSE | [HTTP-сервер](/libraries/net-http/), [REST-сервис](/libraries/practice/) |
| лимиты по ключу | [Rate limiter](/concurrency/practice/#rate-limiter) |
| кэш ответов | [LRU Cache](/basics/practice/#lru-cache) |
| провайдеры LLM | [LLM API из Go](/ai/llm-api/) |
| стриминг, агенты | [Стриминг и инструменты](/ai/streaming-tools/), [Реестр инструментов](/ai/practice/#реестр-инструментов-для-агента) |
| индексирование | [Pipeline](/concurrency/patterns/#pipeline-конвейер), [Worker pool](/concurrency/practice/#worker-pool), [Нарезка](/ai/practice/#нарезка-текста-для-rag) |
| хранение | [pgx](/databases/postgres-pgx/), [миграции и sqlc](/databases/migrations-sqlc/), pgvector |
| телеметрия | [Батчер для ClickHouse](/databases/practice/#пакетная-запись-событий-в-clickhouse) |
| деплой | [Docker](/devops/docker/), [Kubernetes](/devops/kubernetes/), [graceful shutdown](/devops/practice/#graceful-shutdown) |
