---
title: 10. gRPC и Protobuf
description: gRPC и Protocol Buffers на Go от контракта до продакшена — формат и эволюция схем, buf, все четыре вида RPC, коды ошибок, дедлайны, метаданные, interceptors, повторы, проверка здоровья, балансировка в Kubernetes, TLS, тесты через bufconn.
---

# Модуль 10. gRPC и Protobuf

Внутри AI-платформы сервисы постоянно вызывают друг друга: шлюз — сервис инференса, агент — поиск по базе знаний, индексатор — эмбеддинги. Для такого общения REST с JSON неудобен: схема живёт в документации, клиентов пишут вручную, стриминг токенов приходится собирать из SSE. gRPC решает это одним контрактом: по `.proto`-файлу генерируются типы, сервер и клиент для Go и любого другого языка, а стриминг в обе стороны встроен.

Краткое знакомство было в [модуле 3](/libraries/grpc/). Здесь — всё, что нужно, чтобы запустить gRPC-сервис в продакшене. Сквозной пример — **сервис инференса** `examples/grpc`: контракт `proto/inference/v1/inference.proto`, сервер со всеми четырьмя видами RPC, interceptors для логов, ключей и паник, клиент с повторами и тесты. Сервер отвечает и моделью-эхом, и настоящей локальной Qwen через Ollama.

| Урок | Темы |
|---|---|
| [Protobuf](/grpc/protobuf/) | формат сообщений и varint, типы, `optional`, `oneof`, `enum`, well-known types, правила эволюции схем, `buf lint` и `buf breaking`, JSON |
| [Сервисы gRPC](/grpc/services/) | генерация кода, унарные и потоковые RPC, клиент, коды ошибок, дедлайны и отмена, метаданные |
| [gRPC в продакшене](/grpc/production/) | interceptors, повторы и service config, health и reflection, keepalive и балансировка в Kubernetes, TLS и mTLS, graceful shutdown, тесты через bufconn, gRPC или REST |
| [Практикум](/grpc/practice/) | varint и zigzag, LeetCode 271, кадры gRPC, заголовок `grpc-timeout` |

## Запустить пример

```bash
INFERENCE_API_KEYS=dev-key go run ./examples/grpc/cmd/inferd &      # сервер на :9090
export INFERENCE_API_KEY=dev-key
go run ./examples/grpc/cmd/infer complete "привет из клиента"
go run ./examples/grpc/cmd/infer stream "раз два три"
printf '/ping\nкак дела\n' | go run ./examples/grpc/cmd/infer chat
```

С настоящей моделью (нужен запущенный Ollama из [модуля 15](/ai/llm-api/#локальные-модели-ollama-и-qwen)):

```bash
INFERENCE_API_KEYS=dev-key LLM_MODEL=qwen3.5:2b go run ./examples/grpc/cmd/inferd -model llm
```

## Упражнения модуля

@exercise grpc/frame

@exercise grpc/timeout
