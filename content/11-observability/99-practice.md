---
title: Практикум: наблюдаемость
description: Find Median from Data Stream (LeetCode 295) и почему Prometheus оценивает квантили, Logger Rate Limiter (LeetCode 359) и обработчик slog, подавляющий повторы, сервис askd с логами, метриками и трейсами, упражнения — histogram_quantile и заголовок traceparent.
---

Решения — в `problems/observability/` и `examples/observability/`, проверка: `go test -race ./problems/observability/... ./examples/observability/...`.

## Find Median from Data Stream

<span class="badge hard">Hard</span> [LeetCode 295. Find Median from Data Stream](https://leetcode.com/problems/find-median-from-data-stream/) · тема: **кучи, квантили**

Добавлять числа из потока и в любой момент отвечать медианой. Две кучи: максимальная для меньшей половины и минимальная для большей. Добавление за O(log n), ответ за O(1).

Это точный квантиль, но он хранит **все значения**. На тысячах рядов метрик, по миллиону запросов в каждом, так не получится. Поэтому Prometheus хранит гистограмму из десятка счётчиков и **оценивает** квантиль. Тест — дифференциальный фаззинг против сортировки.

<details>
<summary>Решение и тесты</summary>

@include problems/observability/median/solution.go

@include problems/observability/median/solution_test.go

</details>

## Logger Rate Limiter

<span class="badge easy">Easy</span> [LeetCode 359. Logger Rate Limiter](https://leetcode.com/problems/logger-rate-limiter/) · тема: **хэш-таблица, slog.Handler**

Задача LeetCode: печатать сообщение, только если такое же не печаталось 10 секунд. В продакшене это обработчик slog. Одинаковая ошибка, которая повторяется тысячи раз в секунду, даёт одну строку за окно, а первая строка после окна сообщает, сколько повторов подавлено.

Детали, которые проверяют тесты:
- состояние общее для копий логгера после `With`: окно одно на весь логгер;
- `Record` перед добавлением атрибута клонируется (`r.Clone()`), так требует документация `slog`;
- 20 горутин по 50 одинаковых записей дают ровно одну строку.

<details>
<summary>Решение</summary>

@include problems/observability/logdedup/solution.go

</details>

<details>
<summary>Тесты</summary>

@include problems/observability/logdedup/solution_test.go

</details>

## Сервис askd

<span class="badge hard">Проект</span> · тема: **логи, метрики и трейсы вместе**

HTTP-сервис из уроков: поиск по базе знаний, вызов модели по gRPC, свои спаны с атрибутами `gen_ai.*`, метрики токенов и ошибок.

<details>
<summary>Сервис</summary>

@include examples/observability/ask/ask.go

</details>

<details>
<summary>Тесты сервиса</summary>

@include examples/observability/ask/ask_test.go

</details>

<details>
<summary>Тесты логов, метрик и распространения трейса</summary>

@include examples/observability/obs/obs_test.go

</details>

<details>
<summary>main: сборка всего вместе</summary>

@include examples/observability/cmd/askd/main.go

</details>

При первом живом запуске сервис ответил `"sources":[]` на вопрос «Что такое горутина?». Поиск разбивал вопрос по пробелам, и слово «горутина?» со знаком вопроса не находилось ни в одном документе. Юнит-тест этого не ловил: в нём вопрос был без знака препинания. Теперь слова выделяются через `unicode.IsLetter`, а тест задаёт вопрос так, как его задаст человек.

## Упражнения

@exercise observability/histquantile

@exercise observability/traceparent

## Дополнительно

- **Время до первого токена.** Добавьте в `askd` стриминговый маршрут поверх `StreamComplete` и гистограмму `llm_time_to_first_token_seconds`.
- **Метрики gRPC.** Подключите к `inferd` метрики OpenTelemetry (`otelgrpc` пишет `rpc.server.duration`) через экспортёр Prometheus `go.opentelemetry.io/otel/exporters/prometheus`.
- **Алерт на утечку горутин.** Напишите правило, которое срабатывает, если `go_goroutines` растёт час подряд (`deriv`).
- **Логи в трейсе.** Записывайте важные события запроса не только в лог, но и событием спана (`span.AddEvent`), и сравните, где их удобнее искать.
