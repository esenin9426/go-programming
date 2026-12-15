---
title: В продакшен
description: Как эталонная платформа выходит в продакшен — один Dockerfile на все сервисы, compose со всей системой, Kubernetes через kustomize с headless-сервисом для gRPC, пробами, HPA, PDB и NetworkPolicy, алерты, CI/CD и чек-лист запуска.
---

Всё, что ниже, лежит в `deploy/platform`. Файлы проверены так, как это можно сделать без кластера и Docker-демона: `docker compose config`, `kubectl kustomize`, строгий разбор итоговых манифестов типами `k8s.io/api` (опечатка вроде `readinesProbe` ловится), `promtool check rules` и `promtool check config`. Запуск в настоящем кластере — ваше упражнение на этапе 6.

## Образ

@include deploy/platform/Dockerfile dockerfile

Один Dockerfile на все сервисы: какой бинарник собрать, решает `--build-arg CMD`. Остальное — как в [уроке про Docker](/devops/docker/#multi-stage-dockerfile): статическая сборка, `-trimpath`, distroless-образ без shell и пакетного менеджера, пользователь `nonroot`. Кэши модулей и сборки (`--mount=type=cache`) живут между запусками `docker build`, поэтому пересборка после правки одного файла занимает секунды.

## Вся система локально

@include deploy/platform/compose.yaml yaml

Шлюз ходит в inferd по адресу `dns:///inferd:9090` — так же, как в кластере. Если запустить `docker compose up --scale inferd=3`, DNS Docker вернёт три адреса, и `round_robin` в клиенте шлюза распределит вызовы между ними.

## Kubernetes

Манифесты собираются kustomize — он встроен в `kubectl`:

```bash
kubectl kustomize deploy/platform/k8s     # посмотреть итог
kubectl apply -k deploy/platform/k8s      # применить
```

@include deploy/platform/k8s/kustomization.yaml yaml

`secretGenerator` добавляет к имени Secret хэш содержимого (`gateway-keys-mkm2cmk4f7`) и подставляет это имя во все ссылки. Новые ключи — новое имя — новый шаблон пода — плавный перезапуск шлюза. С обычным Secret поды продолжили бы работать со старыми ключами до случайного перезапуска.

### Сервис инференса

@include deploy/platform/k8s/inferd.yaml yaml

Главное здесь — `clusterIP: None`. Обычный Service балансирует **соединения**, а gRPC держит одно долгое HTTP/2-соединение и пускает по нему все вызовы. Шлюз открыл бы одно соединение к одному поду inferd, и все генерации пошли бы туда, а новые реплики простаивали бы. Headless-сервис отдаёт через DNS адреса всех подов, и клиент сам распределяет вызовы ([балансировка в Kubernetes](/grpc/production/#балансировка-в-kubernetes)). Плюс `MaxConnectionAge` в inferd: раз в 5 минут клиент переподключается и видит новые поды после масштабирования.

Пробы — встроенные gRPC-пробы Kubernetes: они вызывают стандартный `grpc.health.v1.Health/Check`, который inferd уже реализует.

### Шлюз

@include deploy/platform/k8s/gateway.yaml yaml

Цепочка остановки пода рассчитана по времени:

```text
под помечен на удаление
  ├─ убирается из Endpoints сервиса (асинхронно, до нескольких секунд)
  └─ preStop: sleep 5 с      ← запросы, пришедшие по старому списку, ещё обслуживаются
SIGTERM → srv.Shutdown(25 с)   ← новых соединений нет, идущие SSE-стримы дописываются
terminationGracePeriodSeconds: 35 > 5 + 25 — SIGKILL не прервёт штатную остановку
```

Действие `preStop.sleep` не требует `sleep` внутри образа — в distroless его и нет. Оно появилось в Kubernetes 1.29 и включено по умолчанию с 1.30.

`GOMEMLIMIT` берётся из лимита памяти контейнера: сборщик мусора начинает работать активнее до того, как контейнер убьёт OOM killer ([ресурсы и Go-рантайм](/devops/kubernetes/#ресурсы-и-go-рантайм)).

### Сеть

@include deploy/platform/k8s/networkpolicy.yaml yaml

Ключ между шлюзом и inferd — первая линия защиты, NetworkPolicy — вторая: даже утёкший ключ бесполезен из чужого пода. Следующий шаг — mTLS с идентификацией сервиса по сертификату, как в [уроке об авторизации между сервисами](/security/authorization/#между-сервисами); в кластере его обычно даёт service mesh (Linkerd, Istio).

## Алерты

@include deploy/platform/alerts.yml yaml

Алерт с `severity: page` будит дежурного — таких должно быть мало, и каждый означает, что пользователи страдают прямо сейчас. Остальное — `ticket`: разобрать в рабочее время. Правило записи `model:llm_tokens:rate1h` заранее считает расход токенов по моделям — дашборд расходов строится на нём, а не на сырых счётчиках.

## CI/CD

Workflow из [модуля 12](/github/) покрывают платформу без изменений:

| Проверка | Что ловит |
|---|---|
| `go test -race ./...` | все тесты шлюза, включая отмену генерации при уходе клиента |
| golangci-lint, gosec | непроверенные ошибки, небезопасные конструкции |
| `buf lint`, `buf breaking`, проверка `buf generate` | несовместимое изменение `inference.proto`, забытая перегенерация |
| govulncheck каждый день | новые уязвимости в зависимостях и в самом Go |
| GoReleaser + SBOM | воспроизводимые бинарники со списком зависимостей |

Деплой — образ с тегом коммита и `kubectl apply -k` из workflow или Argo CD ([деплой из GitHub](/github/deploy/)). Версию образа меняет `images:` в `kustomization.yaml` — одна строка в PR вместо правки манифестов.

## Чек-лист запуска

- [ ] Ключи: в git только `keys.example.jsonl`; настоящие — из менеджера секретов; ключ между сервисами уникален для окружения.
- [ ] `kubectl rollout restart deployment/gateway` под нагрузкой (`hey -z 60s`) — ни одной 5xx.
- [ ] Удаление пода inferd во время нагрузки — запросы `Complete` повторяются, стримы обрываются с понятной ошибкой.
- [ ] Остановка всех подов inferd — шлюз отвечает 503 с `Retry-After`, `/readyz` красный, алерт `GatewayHighErrorRate` срабатывает.
- [ ] В Jaeger один трейс показывает шлюз, gRPC-вызов и генерацию.
- [ ] Метрики на порту 9102 не доступны снаружи кластера.
- [ ] govulncheck чистый, Go — последний патч (на момент написания курса govulncheck находил 7 уязвимостей стандартной библиотеки в Go 1.27.3; [цепочка поставки](/security/supply-chain/)).

## Проверьте себя

```quiz
? Почему сервис inferd сделан headless (clusterIP: None)?
+ gRPC держит одно долгое соединение, а обычный Service балансирует соединения; headless отдаёт адреса всех подов, и клиент распределяет вызовы сам
- headless-сервисы быстрее
- gRPC не работает через ClusterIP
- чтобы inferd был недоступен снаружи

? Зачем в kustomize использовать secretGenerator, а не обычный Secret?
+ имя Secret зависит от содержимого, поэтому смена ключей меняет шаблон пода и запускает плавный перезапуск
- он шифрует секреты в git
- обычный Secret нельзя смонтировать файлом
- так секреты не попадают в etcd

? Под шлюза удаляется. Зачем preStop с паузой 5 секунд?
+ пока под убирают из Endpoints, на него ещё приходят запросы, и их нужно обслужить
- чтобы успеть записать логи
- Kubernetes требует preStop для HTTP-сервисов
- чтобы освободить порт

? Какое значение terminationGracePeriodSeconds корректно для шлюза с preStop 5 с и Shutdown 25 с?
+ больше 30, например 35
- 25
- 5
- 0 — тогда остановка быстрее
> Время grace period отсчитывается с начала preStop; если он кончится раньше Shutdown, процесс получит SIGKILL посреди стримов.

? Что защищает inferd от вызовов из чужого пода, у которого есть ключ?
+ NetworkPolicy, разрешающая входящие соединения только от подов шлюза
- PodDisruptionBudget
- readinessProbe
- HPA
```
