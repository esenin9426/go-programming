---
title: Метрики
description: Метрики Go-сервиса с Prometheus — модель pull, счётчики, датчики, гистограммы и summary, метрики RED, имена и метки, взрыв кардинальности, свой реестр, метрики рантайма Go, exemplars со ссылкой на трейс, PromQL rate и histogram_quantile, алерты по симптомам, метрики LLM, тесты через testutil.
---

## Модель Prometheus

Prometheus сам **приходит** к сервису (pull) раз в 15–30 секунд за `GET /metrics` и сохраняет текущие значения всех метрик. Сервис ничего не отправляет и не знает, кто его читает. Это значит:

- метрики — **числа**, которые сервис держит в памяти: счётчики и датчики;
- никаких событий: «запрос пришёл» превращается в `http_requests_total++`;
- сервис сам по себе ничего не хранит — историю строит Prometheus.

Что видит Prometheus у `askd` (из живого запуска курса):

```text
http_requests_total{code="200",method="POST",route="POST /v1/ask"} 1.0
http_requests_total{code="400",method="POST",route="POST /v1/ask"} 1.0
http_request_duration_seconds_sum{method="POST",route="POST /v1/ask"} 0.461252039
http_request_duration_seconds_count{method="POST",route="POST /v1/ask"} 2
http_requests_in_flight 1.0
llm_tokens_total{kind="completion",model="echo"} 9.0
llm_tokens_total{kind="prompt",model="echo"} 9.0
```

Каждая комбинация имени и меток — отдельный **временной ряд**.

## Типы метрик

| Тип | Что | Пример | Операции |
|---|---|---|---|
| **Counter** | только растёт (сбрасывается при перезапуске) | запросы, ошибки, токены, байты | `Inc`, `Add` |
| **Gauge** | текущее значение, может уменьшаться | запросы в работе, размер очереди, память | `Set`, `Inc`, `Dec` |
| **Histogram** | распределение по корзинам | время ответа, размер запроса | `Observe` |
| **Summary** | квантили, посчитанные в процессе | — | `Observe` |

Сам по себе счётчик бесполезен: «1 532 801 запрос с момента старта». Смысл появляется в PromQL: `rate(http_requests_total[5m])` — запросов в секунду за последние 5 минут, и перезапуски сервиса `rate` учитывает сам.

**Histogram или Summary.** Summary считает квантили в процессе, и их **нельзя сложить** между подами: среднее 95-х перцентилей десяти подов — не 95-й перцентиль сервиса. Гистограмма хранит счётчики по корзинам, которые складываются, а квантиль считается в Prometheus по сумме. Используйте гистограммы.

## Метрики RED

Для любого сервиса, обрабатывающего запросы, начните с трёх:

- **R**ate — запросов в секунду;
- **E**rrors — доля ошибок;
- **D**uration — распределение времени ответа.

Middleware курса даёт все три:

@include examples/observability/obs/metrics.go

### Свой реестр

`prometheus.NewRegistry()` вместо глобального `prometheus.DefaultRegisterer`. С глобальным реестром второй вызов `NewHTTPMetrics` (во втором тесте) падает с паникой «duplicate metrics collector registration attempted». Свой реестр создаётся в `main` и передаётся как зависимость.

Метрики рантайма Go — горутины, память, сборщик мусора — регистрируются явно:

```go
reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
mux.Handle("GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{EnableOpenMetrics: true}))
```

## Кардинальность

Каждое уникальное значение метки — новый ряд в памяти Prometheus. Метка `path` с путём `/notes/123` создаёт ряд на каждую заметку. Через неделю у Prometheus десятки миллионов рядов, и он падает по памяти. Это самая частая авария с метриками.

**Правило:** значения метки — из маленького **заранее известного** набора. Маршрут (`GET /notes/{id}`), метод, код ответа, имя модели — можно. ID пользователя, путь, текст ошибки, ID запроса — нельзя. Им место в логах и трейсах.

Поэтому middleware курса берёт метку `route` из шаблона `ServeMux` (`mux.Handler(r)` возвращает шаблон), а несовпавшие пути собирает в `unmatched`. Тест `TestHTTPMetrics` проверяет, что три разных пути дают один ряд маршрута.

## Гистограммы и квантили

Гистограмма — это счётчики «сколько наблюдений не больше границы»:

```text
http_request_duration_seconds_bucket{le="0.1"}  50
http_request_duration_seconds_bucket{le="0.5"}  90
http_request_duration_seconds_bucket{le="1"}    99
http_request_duration_seconds_bucket{le="+Inf"} 100
```

95-й перцентиль:

```promql
histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket{route="POST /v1/ask"}[5m])))
```

Prometheus находит корзину, где лежит 95-е наблюдение из 100 (между 0,5 и 1 с), и считает, что внутри корзины значения распределены равномерно: 0,5 + 0,5 × 5/9 ≈ 0,78 с. Это **оценка**, и её точность зависит от границ корзин. Границы нужно выбирать под свои задержки: у API с LLM ответы идут от миллисекунд (кэш) до минуты (длинная генерация), поэтому стандартные `prometheus.DefBuckets` (до 10 с) не подходят. Реализовать `histogram_quantile` самому — [упражнение модуля](/observability/practice/#упражнения).

## Exemplars: от графика к трейсу

Exemplar — пример конкретного наблюдения с ID трейса, прикреплённый к корзине гистограммы. Middleware курса записывает их через `ObserveWithExemplar`, если запрос трейсится. В формате OpenMetrics это выглядит так (из живого запуска):

```text
http_request_duration_seconds_bucket{method="POST",route="POST /v1/ask",le="0.5"} 2 # {trace_id="7fbdb3beba0305dfec03e8f0d910af74"} 0.461223661 1.797342993857885e+09
```

В Grafana на графике задержек появляются точки, и щелчок по медленной открывает её трейс. Нужны формат OpenMetrics (`EnableOpenMetrics: true`) и флаг Prometheus `--enable-feature=exemplar-storage`.

## PromQL: самое нужное

```promql
# запросов в секунду по маршрутам
sum by (route) (rate(http_requests_total[5m]))

# доля ошибок 5xx
sum(rate(http_requests_total{code=~"5.."}[5m])) / sum(rate(http_requests_total[5m]))

# токены в минуту по моделям
sum by (model) (rate(llm_tokens_total[5m])) * 60

# горутины — растущая линия означает утечку
go_goroutines{job="askd"}
```

`rate` — только для счётчиков. Для датчика берут значение как есть или `avg_over_time`.

## Алерты

Алертить нужно **симптомы**, которые видит пользователь — ошибки и задержку, — а не причины вроде «CPU 80 %». Высокий CPU при нормальных ответах — не проблема, а медленные ответы при низком CPU — проблема.

@include deploy/observability/alerts.yml yaml

`for: 5m` отсекает короткие всплески: алерт срабатывает, только если условие держится 5 минут. `severity: page` будит дежурного, `ticket` создаёт задачу на утро.

## Метрики LLM

Для AI-платформы к RED добавляются свои метрики: модель — самая дорогая и самая медленная часть.

| Метрика | Тип | Зачем |
|---|---|---|
| `llm_tokens_total{model,kind}` | counter | расход и стоимость по моделям |
| `llm_request_duration_seconds{model,code}` | histogram | время ответа модели отдельно от всего запроса |
| время до первого токена | histogram | то, что пользователь ощущает как «задержку» при стриминге |
| `llm_requests_in_flight{model}` | gauge | загрузка GPU-сервера; основа для лимитов |

Метки — имя модели и вид токенов. Не команда и не пользователь: для расходов по командам курс пишет события в ClickHouse ([модуль 5](/databases/practice/#пакетная-запись-событий-в-clickhouse)), где высокая кардинальность не проблема.

## Тесты метрик

```go
reg := prometheus.NewRegistry()
h := obs.NewHTTPMetrics(reg).Wrap(mux)
// ... запросы через httptest ...
want := `
# HELP http_requests_total HTTP-запросы по маршруту и коду ответа.
# TYPE http_requests_total counter
http_requests_total{code="200",method="GET",route="GET /notes/{id}"} 2
`
err := testutil.GatherAndCompare(reg, strings.NewReader(want), "http_requests_total")
```

`testutil.ToFloat64(counter.WithLabelValues(...))` возвращает значение одного ряда, `testutil.CollectAndCount` — число рядов (удобно проверять, что кардинальность не растёт).

## Проверьте себя

```quiz
? Почему гистограммы предпочтительнее Summary для времени ответа?
+ счётчики корзин гистограмм складываются между подами, а квантили Summary — нет
- Summary не поддерживается в Go
- гистограммы точнее всегда
- Summary нельзя отдать по `/metrics`

? Какая метка допустима для `http_requests_total`?
+ шаблон маршрута `GET /notes/{id}`
- путь запроса `/notes/123`
- ID пользователя
- текст ошибки

? Что вернёт `rate(http_requests_total[5m])`?
+ среднее число запросов в секунду за последние 5 минут с учётом перезапусков
- число запросов за 5 минут
- общее число запросов
- время ответа

? Почему стандартные `prometheus.DefBuckets` плохо подходят для API с LLM?
+ они заканчиваются на 10 с, а генерация может идти минуту — все долгие ответы попадут в одну корзину `+Inf`
- в них слишком много корзин
- они в миллисекундах
- они не работают с `histogram_quantile`

? Что лучше алертить?
+ долю ошибок и задержку, которые видит пользователь
- загрузку CPU выше 80 %
- каждую строку лога уровня Error
- число горутин больше 100

? Что даёт exemplar в гистограмме?
+ ссылку на конкретный трейс медленного запроса прямо с графика
- точное значение квантиля
- дополнительную метку без роста кардинальности
- сжатие данных
```
