---
title: 2. Конкурентность
description: Горутины, каналы, select, пакет sync, context, паттерны и детектор гонок.
---

# Модуль 2. Асинхронное и многопоточное программирование

Конкурентность — главная причина выбрать Go. В модуле разбираем, как она устроена и как писать её без гонок и утечек.

> **Конкурентность ≠ параллелизм.** Конкурентность — это структура программы из независимо выполняющихся частей. Параллелизм — одновременное выполнение на нескольких ядрах. Go даёт первое, а рантайм превращает его во второе, если есть ядра.

| Урок | Ключевые темы |
|---|---|
| [Горутины и планировщик](/concurrency/goroutines/) | `go`, модель G-M-P, `GOMAXPROCS`, `WaitGroup` |
| [Каналы и select](/concurrency/channels-select/) | буферизация, закрытие, направленные каналы, `select`, таймауты |
| [Пакет sync и atomic](/concurrency/sync/) | `Mutex`, `RWMutex`, `Once`, `Cond`, `Pool`, `sync.Map`, атомики |
| [context](/concurrency/context/) | отмена, дедлайны, значения, `WithCancelCause`, `AfterFunc` |
| [Паттерны](/concurrency/patterns/) | worker pool, pipeline, fan-out/fan-in, errgroup, семафор, rate limiting |
| [Гонки, утечки и модель памяти](/concurrency/race-memory-model/) | `-race`, happens-before, утечки горутин, deadlock, профилирование |
| [Практикум](/concurrency/practice/) | раздел Concurrency LeetCode + практические задачи |
