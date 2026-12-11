---
title: Практикум: базы данных
description: SQL-задачи LeetCode (JOIN, оконные функции, агрегаты) с решениями для PostgreSQL и ClickHouse, репозиторий на pgx и батчер для ClickHouse.
---

Практикум из двух частей: SQL-задачи LeetCode (раздел [Database](https://leetcode.com/problemset/database/), выбирайте диалект **PostgreSQL**) и Go-код для работы с базами.

## Часть 1. SQL

### Combine Two Tables

<span class="badge easy">Easy</span> [LeetCode 175. Combine Two Tables](https://leetcode.com/problems/combine-two-tables/) · тема: **LEFT JOIN**

Для каждого человека вывести имя, фамилию, город и штат; если адреса нет — `NULL`.

<details>
<summary>Решение</summary>

```sql
SELECT p.firstName, p.lastName, a.city, a.state
FROM Person p
LEFT JOIN Address a ON a.personId = p.personId;
```

`LEFT JOIN` сохраняет все строки левой таблицы. Частая ошибка — `INNER JOIN`, теряющий людей без адреса.

</details>

### Second Highest Salary

<span class="badge medium">Medium</span> [LeetCode 176. Second Highest Salary](https://leetcode.com/problems/second-highest-salary/) · тема: **подзапрос, DISTINCT, NULL**

Вернуть вторую по величине **уникальную** зарплату или `NULL`, если её нет.

<details>
<summary>Решение</summary>

```sql
SELECT (
    SELECT DISTINCT salary
    FROM Employee
    ORDER BY salary DESC
    LIMIT 1 OFFSET 1
) AS "SecondHighestSalary";
```

Скалярный подзапрос возвращает `NULL`, если строк нет, — поэтому внешний `SELECT` всегда даёт ровно одну строку.

</details>

### Consecutive Numbers

<span class="badge medium">Medium</span> [LeetCode 180. Consecutive Numbers](https://leetcode.com/problems/consecutive-numbers/) · тема: **оконная функция LAG**

Найти числа, встречающиеся не менее трёх раз подряд.

<details>
<summary>Решение</summary>

```sql
SELECT DISTINCT num AS "ConsecutiveNums"
FROM (
    SELECT num,
           LAG(num, 1) OVER (ORDER BY id) AS prev1,
           LAG(num, 2) OVER (ORDER BY id) AS prev2
    FROM Logs
) t
WHERE num = prev1 AND num = prev2;
```

</details>

### Department Top Three Salaries

<span class="badge hard">Hard</span> [LeetCode 185. Department Top Three Salaries](https://leetcode.com/problems/department-top-three-salaries/) · тема: **DENSE_RANK и PARTITION BY**

В каждом отделе вывести сотрудников с тремя наибольшими уникальными зарплатами.

<details>
<summary>Решение</summary>

```sql
WITH ranked AS (
    SELECT d.name AS department,
           e.name AS employee,
           e.salary,
           DENSE_RANK() OVER (PARTITION BY e.departmentId ORDER BY e.salary DESC) AS rnk
    FROM Employee e
    JOIN Department d ON d.id = e.departmentId
)
SELECT department AS "Department", employee AS "Employee", salary AS "Salary"
FROM ranked
WHERE rnk <= 3;
```

`DENSE_RANK` даёт одинаковый ранг равным зарплатам без «дыр» (1, 1, 2), в отличие от `RANK` (1, 1, 3) и `ROW_NUMBER` (1, 2, 3).

В ClickHouse то же самое короче: `ORDER BY departmentId, salary DESC LIMIT 3 BY departmentId` — но это даёт три **строки**, а не три уникальные зарплаты. Аналог `DENSE_RANK` в ClickHouse тоже есть: `dense_rank() OVER (...)`.

</details>

### Rising Temperature

<span class="badge easy">Easy</span> [LeetCode 197. Rising Temperature](https://leetcode.com/problems/rising-temperature/) · тема: **self-join, арифметика дат**

Найти дни, когда температура выше, чем накануне.

<details>
<summary>Решение</summary>

```sql
SELECT w.id
FROM Weather w
JOIN Weather y ON w.recordDate = y.recordDate + 1  -- DATE + integer = следующий день в PostgreSQL
WHERE w.temperature > y.temperature;
```

Через `LAG` нельзя: в данных могут быть пропущенные дни, а сравнивать нужно именно с календарным «вчера».

</details>

### Game Play Analysis IV

<span class="badge medium">Medium</span> [LeetCode 550. Game Play Analysis IV](https://leetcode.com/problems/game-play-analysis-iv/) · тема: **retention — метрика удержания**

Доля игроков, которые зашли на следующий день после первого входа (округлить до 2 знаков). Это классическая продуктовая метрика *Day-1 retention*.

<details>
<summary>Решение (PostgreSQL)</summary>

```sql
WITH first_login AS (
    SELECT player_id, MIN(event_date) AS d
    FROM Activity
    GROUP BY player_id
)
SELECT ROUND(
    COUNT(a.player_id)::numeric / (SELECT COUNT(*) FROM first_login), 2
) AS fraction
FROM first_login f
JOIN Activity a ON a.player_id = f.player_id AND a.event_date = f.d + 1;
```

</details>

<details>
<summary>Та же метрика в ClickHouse</summary>

```sql
SELECT round(countIf(returned) / count(), 2) AS fraction
FROM (
    SELECT player_id,
           has(groupArray(event_date), min(event_date) + 1) AS returned
    FROM Activity
    GROUP BY player_id
);
```

В ClickHouse избегают JOIN больших таблиц: агрегаты (`groupArray`, `countIf`) обычно быстрее. Для воронок есть специальные функции `retention()` и `windowFunnel()`.

</details>

### Average Time of Process per Machine

<span class="badge easy">Easy</span> [LeetCode 1661. Average Time of Process per Machine](https://leetcode.com/problems/average-time-of-process-per-machine/) · тема: **self-join против условных агрегатов**

Для каждой машины — среднее время процесса (`end − start`), округлить до 3 знаков.

<details>
<summary>Решение (PostgreSQL)</summary>

```sql
SELECT s.machine_id,
       ROUND(AVG(e.timestamp - s.timestamp)::numeric, 3) AS processing_time
FROM Activity s
JOIN Activity e
  ON e.machine_id = s.machine_id
 AND e.process_id = s.process_id
 AND s.activity_type = 'start'
 AND e.activity_type = 'end'
GROUP BY s.machine_id;
```

</details>

<details>
<summary>Без JOIN — в стиле ClickHouse</summary>

```sql
SELECT machine_id,
       round((sumIf(timestamp, activity_type = 'end') - sumIf(timestamp, activity_type = 'start'))
             / uniqExact(process_id), 3) AS processing_time
FROM Activity
GROUP BY machine_id;
```

Один проход по таблице вместо соединения — так считают метрики латентности LLM-запросов по событиям `request_start`/`request_end`.

</details>

## Часть 2. Go

### Репозиторий заметок на pgx

<span class="badge medium">Практика</span> · тема: **pgxpool, CollectRows, keyset-пагинация, COPY, транзакции**

Таблица `notes(id, author, title, body, tags[], created_at)`. Реализуйте `Create`, `Get` (с `ErrNotFound`), `ListByTag` с пагинацией по курсору, `BulkInsert` через COPY и `TransferAll` — перенос всех заметок одного автора другому в транзакции.

```bash
docker compose up -d postgres
PG_DSN=postgres://app:app@localhost:5432/app?sslmode=disable go test -v ./problems/databases/repo/
```

<details>
<summary>Решение</summary>

@include problems/databases/repo/repo.go

@include problems/databases/repo/repo_test.go

</details>

### Пакетная запись событий в ClickHouse

<span class="badge hard">Практика</span> · тема: **каналы, select, ticker, дженерики, интерфейсы**

Сотни горутин генерируют события. Нужен `Batcher[T]`, который копит их и пишет в `Sink` пачкой, когда набралось `size` событий **или** прошло `interval`. `Add` должен блокироваться при переполнении буфера (backpressure), `Close` — дописывать остаток. Для ClickHouse реализуйте `Sink` на `PrepareBatch`.

<details>
<summary>Решение: батчер</summary>

@include problems/databases/eventsagg/batcher.go

@include problems/databases/eventsagg/batcher_test.go

</details>

<details>
<summary>Решение: Sink для ClickHouse</summary>

@include problems/databases/eventsagg/clickhouse.go

</details>

## Дополнительно

| Задача | Тема |
|---|---|
| [184. Department Highest Salary](https://leetcode.com/problems/department-highest-salary/) | JOIN + подзапрос / оконная функция |
| [178. Rank Scores](https://leetcode.com/problems/rank-scores/) | `DENSE_RANK` |
| [1193. Monthly Transactions I](https://leetcode.com/problems/monthly-transactions-i/) | условная агрегация, даты |
| [1321. Restaurant Growth](https://leetcode.com/problems/restaurant-growth/) | скользящее окно `ROWS BETWEEN 6 PRECEDING` |
| [1164. Product Price at a Given Date](https://leetcode.com/problems/product-price-at-a-given-date/) | «последнее значение на дату» |

Практика: напишите Go-джоб, который каждые 10 секунд переносит новые заметки из Postgres (по курсору `id`) в ClickHouse через `Batcher`.
