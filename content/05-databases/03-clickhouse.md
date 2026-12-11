---
title: ClickHouse
description: Колоночное хранение, движок MergeTree, драйвер clickhouse-go v2, батчевая вставка, аналитические запросы, материализованные представления.
---

ClickHouse — колоночная СУБД для аналитики: агрегирует миллиарды строк за секунды. В AI-платформе в неё пишут телеметрию LLM-запросов (модель, токены, задержка, стоимость), логи и события продукта.

## Почему он быстрый

- **Колоночное хранение:** запрос `SELECT avg(latency)` читает с диска только колонку `latency`.
- **Сжатие:** однотипные данные в колонке сжимаются в 5–20 раз.
- **Векторное выполнение:** обработка блоками, SIMD, все ядра.
- **Разреженный первичный индекс** по `ORDER BY` — пропуск ненужных блоков.

Цена: нет классических транзакций, `UPDATE`/`DELETE` — тяжёлые «мутации», вставлять нужно **редко и крупно**.

## Таблица MergeTree

```sql
CREATE TABLE llm_requests (
    ts            DateTime64(3),
    request_id    UUID,
    user_id       UInt64,
    model         LowCardinality(String),  -- словарное кодирование для повторяющихся строк
    input_tokens  UInt32,
    output_tokens UInt32,
    latency_ms    UInt32,
    cost_usd      Float64,
    status        LowCardinality(String)
) ENGINE = MergeTree
PARTITION BY toYYYYMM(ts)          -- удобно удалять старые данные целыми партициями
ORDER BY (model, ts)               -- ключ сортировки = главный «индекс»
TTL ts + INTERVAL 180 DAY;         -- автоочистка
```

`ORDER BY` выбирают по самым частым фильтрам запросов. Здесь — «по модели за период».

## Драйвер clickhouse-go v2

```go
conn, err := clickhouse.Open(&clickhouse.Options{
	Addr: []string{"localhost:9000"}, // нативный протокол; HTTP — порт 8123
	Auth: clickhouse.Auth{Database: "default", Username: "app", Password: "app"},
	Settings: clickhouse.Settings{"max_execution_time": 60},
	DialTimeout: 5 * time.Second,
	Compression: &clickhouse.Compression{Method: clickhouse.CompressionLZ4},
})
```

### Вставка пачками

```go
batch, err := conn.PrepareBatch(ctx, "INSERT INTO llm_requests")
if err != nil {
	return err
}
for _, r := range records {
	if err := batch.Append(r.TS, r.RequestID, r.UserID, r.Model, r.In, r.Out, r.Latency, r.Cost, r.Status); err != nil {
		return err
	}
}
return batch.Send()
```

Рекомендация ClickHouse — от тысяч строк на вставку и не чаще раза в секунду. Как собирать события из множества горутин в такие пачки — главная задача [практикума](/databases/practice/#пакетная-запись-событий-в-clickhouse). Альтернатива на стороне сервера — `async_insert=1`: ClickHouse сам буферизует мелкие вставки.

### Чтение

```go
type ModelStat struct {
	Model string  `ch:"model"`
	Reqs  uint64  `ch:"reqs"`
	P95   float64 `ch:"p95"`
	Cost  float64 `ch:"cost"`
}

var stats []ModelStat
err := conn.Select(ctx, &stats, `
	SELECT model,
	       count()                    AS reqs,
	       quantile(0.95)(latency_ms) AS p95,
	       sum(cost_usd)              AS cost
	FROM llm_requests
	WHERE ts >= now() - INTERVAL 1 DAY
	GROUP BY model
	ORDER BY cost DESC`)
```

## Аналитические функции

```sql
-- запросы по часам
SELECT toStartOfHour(ts) AS h, count() FROM llm_requests GROUP BY h ORDER BY h;

-- уникальные пользователи (приближённо и быстро)
SELECT uniq(user_id) FROM llm_requests WHERE ts >= today();

-- доля ошибок по моделям
SELECT model, countIf(status != 'ok') / count() AS error_rate FROM llm_requests GROUP BY model;

-- топ-3 пользователя по расходам в каждой модели
SELECT model, user_id, sum(cost_usd) AS c
FROM llm_requests GROUP BY model, user_id
ORDER BY model, c DESC
LIMIT 3 BY model;
```

## Материализованные представления

Предагрегация при вставке — дашборд читает тысячи строк вместо миллиардов:

```sql
CREATE TABLE llm_hourly (
    h      DateTime,
    model  LowCardinality(String),
    reqs   UInt64,
    tokens UInt64,
    cost   Float64
) ENGINE = SummingMergeTree ORDER BY (model, h);

CREATE MATERIALIZED VIEW llm_hourly_mv TO llm_hourly AS
SELECT toStartOfHour(ts) AS h, model, count() AS reqs,
       sum(input_tokens + output_tokens) AS tokens, sum(cost_usd) AS cost
FROM llm_requests GROUP BY h, model;
```

## PostgreSQL → ClickHouse

Частая архитектура: транзакционные данные живут в Postgres, а в ClickHouse попадают через CDC (Debezium/Kafka) или табличную функцию `postgresql(...)`. Для небольших объёмов достаточно периодического Go-джоба, который читает новые строки из Postgres по курсору и пишет пачками в ClickHouse — это комбинация двух решений из практикума.

## Проверьте себя

```quiz
? Для чего ClickHouse подходит лучше PostgreSQL?
- для транзакций с частыми обновлениями строк
+ для аналитики: агрегаты по миллиардам строк
- для хранения сессий
- для очередей задач

? Почему в ClickHouse данные вставляют пачками, а не по одной строке?
+ каждая вставка создаёт часть (part) на диске, а множество мелких частей перегружает слияния
- ClickHouse не поддерживает вставку одной строки
- так меньше трафик
- из-за ограничений драйвера Go

? Почему ClickHouse быстро считает `sum(price)` по миллиардам строк?
+ колоночное хранение: читается только нужная колонка, сжатая
- все данные хранятся в оперативной памяти
- он использует индексы на каждую колонку
- он не читает данные, а оценивает приблизительно
```
