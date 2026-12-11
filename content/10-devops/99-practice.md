---
title: Практикум: Docker и Kubernetes
description: Graceful shutdown HTTP-сервера, liveness/readiness пробы, LeetCode 1834 Single-Threaded CPU, задания на сборку и деплой.
---

## Graceful shutdown

<span class="badge medium">Практика</span> · тема: **context, http.Server.Shutdown, тест конкурентного сценария**

Напишите `Run(ctx, listener, handler, grace)`: обслуживает запросы, пока не отменят `ctx`, затем даёт активным запросам до `grace` на завершение. Тест: запрос, начатый до «SIGTERM», должен получить полный ответ.

<details>
<summary>Решение</summary>

@include problems/devops/shutdown/shutdown.go

@include problems/devops/shutdown/shutdown_test.go

</details>

## Liveness и readiness пробы

<span class="badge medium">Практика</span> · тема: **параллельные проверки с таймаутом, atomic.Bool**

`/livez` — всегда 200, пока процесс жив. `/readyz` — параллельно проверяет все зависимости с общим таймаутом, возвращает JSON со статусом каждой и 503, если хоть одна упала. Метод `Drain()` переводит readiness в 503 на время остановки.

<details>
<summary>Решение</summary>

@include problems/devops/health/health.go

</details>

## Single-Threaded CPU

<span class="badge medium">Medium</span> [LeetCode 1834. Single-Threaded CPU](https://leetcode.com/problems/single-threaded-cpu/) · тема: **container/heap — как работает планировщик**

Задачи `[enqueueTime, processingTime]`. Однопоточный CPU, освободившись, берёт из доступных задачу с наименьшим временем обработки (при равенстве — с меньшим индексом). Верните порядок выполнения.

<details>
<summary>Решение · O(n log n)</summary>

@include problems/devops/singlecpu/solution.go

</details>

Похожие задачи о планировании: [621. Task Scheduler](https://leetcode.com/problems/task-scheduler/), [1882. Process Tasks Using Servers](https://leetcode.com/problems/process-tasks-using-servers/) — практически распределение подов по узлам, [253. Meeting Rooms II](https://leetcode.com/problems/meeting-rooms-ii/) (Premium).

## Задания на сборку и деплой

Эти задания проверяются руками — команды и ожидаемый результат указаны.

1. **Образ.** Соберите `docker build -t shortener:dev .` и убедитесь, что образ меньше 20 МБ (`docker image ls`). Сравните с образом на базе `golang:1.27` без multi-stage.
2. **Compose.** `docker compose up -d`, создайте ссылку через `curl`, проверьте `docker compose logs shortener` — логи в JSON.
3. **Kind.** Разверните `deploy/k8s/shortener.yaml`, выполните `kubectl rollout restart deploy/shortener` и одновременно гоняйте нагрузку:

   ```bash
   kubectl port-forward svc/shortener 8081:80 &
   while true; do curl -s -o /dev/null -w "%{http_code}\n" localhost:8081/livez; done | sort | uniq -c
   ```

   Ожидаемо: только `200`. Затем уберите `hc.Drain()` и паузу из `main.go` и повторите — увидите ошибки во время обновления.
4. **Readiness с БД.** Добавьте в `health.New` проверку `pool.Ping` для Postgres из compose. Остановите Postgres — под должен стать NotReady, но **не** перезапускаться.
5. **client-go.** Напишите утилиту, которая выводит поды с рестартами > 0 и причину последнего завершения.
