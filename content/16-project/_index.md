---
title: 16. Итоговый проект
description: Собираем AI-платформу на Go — HTTP-шлюз с ключами, ролями и лимитами, сервис инференса на gRPC, стриминг токенов, учёт расходов по командам, логи, метрики и трейсы, деплой в Docker и Kubernetes. Есть работающая эталонная реализация с тестами.
---

# Модуль 16. Итоговый проект: AI-платформа на Go

Цель курса — собрать собственную **AI-платформу**: сервис, через который приложения и люди обращаются к моделям, ищут по своим знаниям и запускают агентов, а команда видит расходы и качество. Каждый компонент опирается на пройденные модули.

У проекта есть **эталонная реализация** ядра платформы — она работает, покрыта тестами и разворачивается в Kubernetes. Её можно взять как стартовую точку или сверяться с ней, когда пишете своё.

| Урок | Что делаем |
|---|---|
| [Архитектура](/project/architecture/) | компоненты, данные, API, структура репозитория, откуда берётся каждая часть |
| [План по этапам](/project/milestones/) | 7 этапов от шлюза до продакшена, проверяемые критерии готовности |
| [Эталонная реализация](/project/reference/) | шлюз и сервис инференса: ключи, роли, лимиты, SSE поверх gRPC, учёт токенов, тесты, ошибки, найденные при живом запуске |
| [В продакшен](/project/production/) | Docker, compose со всей системой, Kubernetes (headless-сервис, пробы, HPA, NetworkPolicy), CI/CD, дашборды и алерты, чек-лист запуска |

## Запустить за минуту

```bash
go run ./examples/platform/cmd/gateway keygen -id me -team red -roles admin -rpm 60 >> keys.jsonl
# строка «sk_live_…» в выводе — ваш ключ, он показывается один раз

INFERENCE_API_KEYS=dev-key go run ./examples/grpc/cmd/inferd &   # модель-эхо; с -model llm — Qwen через Ollama
KEYS_FILE=keys.jsonl INFERENCE_API_KEY=dev-key INFERENCE_ADDR=127.0.0.1:9090 \
  go run ./examples/platform/cmd/gateway &

curl -N localhost:8080/v1/chat -H "Authorization: Bearer sk_live_..." \
  -d '{"model":"qwen2.5:7b","stream":true,"messages":[{"role":"user","content":"Привет"}]}'
curl localhost:8080/v1/usage -H "Authorization: Bearer sk_live_..."
curl -s localhost:9102/metrics | grep -E '^(http|llm)_'
```
