---
title: Kubernetes
description: Pod, Deployment, Service, пробы liveness/readiness, ресурсы и GOMEMLIMIT, HPA, ConfigMap и Secret, локальный кластер kind.
---

## Основные объекты

| Объект | Зачем |
|---|---|
| **Pod** | один или несколько контейнеров с общей сетью; смертен и заменяем |
| **Deployment** | держит N реплик пода, делает rolling update и откат |
| **Service** | стабильный DNS-адрес и балансировка между подами |
| **ConfigMap / Secret** | конфигурация и секреты → переменные окружения или файлы |
| **Ingress / Gateway** | вход HTTP-трафика снаружи |
| **Job / CronJob** | разовые и периодические задачи (миграции, переиндексация RAG) |
| **HPA** | автомасштабирование по CPU/памяти/своим метрикам |

## Локальный кластер

```bash
brew install kind kubectl
kind create cluster --name course
docker build -t shortener:dev .
kind load docker-image shortener:dev --name course
kubectl apply -f deploy/k8s/shortener.yaml
kubectl get pods -w
kubectl port-forward svc/shortener 8081:80
```

## Манифест сервиса

@include deploy/k8s/shortener.yaml yaml

## Пробы

- **readinessProbe** — «можно ли слать трафик». Если не готов, под убирается из балансировки Service, но **не перезапускается**. Здесь проверяются зависимости: база, кэш.
- **livenessProbe** — «жив ли процесс». При провале — **рестарт**. Проверяйте только сам процесс (не завис ли), **не** базу: если упадёт Postgres, liveness с проверкой БД перезапустит все поды разом, и станет только хуже.
- **startupProbe** — для медленного старта (загрузка модели в память): пока не прошла, liveness не проверяется.

Реализация на Go — в [практикуме](/devops/practice/#liveness-и-readiness-пробы).

## Ресурсы и Go-рантайм

- `requests` — сколько гарантировано (по ним планировщик выбирает узел); `limits` — потолок.
- При превышении **memory limit** контейнер убивается (OOMKilled). Go GC об этом лимите не знает, поэтому задайте **`GOMEMLIMIT`** немного ниже лимита: GC начнёт работать активнее при приближении к нему. В манифесте значение берётся из `limits.memory`; на практике ставят ~90% от лимита.
- **CPU limit** троттлит процесс. С Go 1.25 рантайм сам выставляет `GOMAXPROCS` по CPU-лимиту cgroup; на более старых версиях используйте `go.uber.org/automaxprocs`.
- Многие команды не ставят CPU limit вовсе (только request), чтобы избежать троттлинга, а memory limit — всегда.

## Конфигурация и секреты

```yaml
apiVersion: v1
kind: Secret
metadata: { name: llm-keys }
type: Opaque
stringData:
  LLM_API_KEY: "..."   # ключ облачного LLM; в реальности — из Vault / External Secrets, не из git
---
# в контейнере Deployment:
envFrom:
  - configMapRef: { name: app-config }
  - secretRef:    { name: llm-keys }
```

Сервис читает их как обычные переменные окружения — код из урока о [конфигурации](/libraries/json-slog-config/#конфигурация) не меняется.

## Rolling update без простоя

`maxUnavailable: 0` + readiness-проба + graceful shutdown дают обновление без единой ошибки у клиентов:

1. Kubernetes поднимает новый под и ждёт readiness.
2. Старый под получает SIGTERM и одновременно удаляется из Endpoints.
3. Сервис переводит readiness в «не готов», ждёт несколько секунд (пока все балансировщики узнают), дорабатывает текущие запросы и выходит.

Шаг 3 — ответственность вашего Go-кода; разбираем в следующем уроке.

## Helm и Kustomize

Для нескольких окружений (dev/stage/prod) манифесты параметризуют: **Kustomize** (встроен в `kubectl apply -k`) накладывает патчи на базу, **Helm** — шаблонизатор с пакетами-чартами. Шаблоны Helm — это `text/template` из стандартной библиотеки Go.

## Упражнение

@exercise devops/envconfig

## Проверьте себя

```quiz
? Чем readiness-проба отличается от liveness-пробы?
+ readiness убирает под из балансировки, пока он не готов; liveness перезапускает зависший под
- ничем
- liveness нужна только для баз данных
- readiness перезапускает под
> Не проверяйте внешние зависимости в liveness: иначе отказ базы перезапустит все поды.

? Как Go 1.25+ определяет `GOMAXPROCS` в контейнере с CPU-лимитом?
+ по CPU-лимиту cgroup контейнера
- по числу ядер узла, как раньше
- всегда 1
- по запросу (requests) CPU

? Зачем задавать `GOMEMLIMIT` чуть ниже лимита памяти контейнера?
+ сборщик мусора будет работать активнее у границы и не даст OOM-killer убить процесс
- это ускоряет запуск
- без него программа не запустится
- чтобы Kubernetes выделил больше памяти
```
