---
title: Практикум: дженерики и паттерны
description: Flatten Nested List Iterator (LeetCode 341) на итераторах Go, Implement Queue using Stacks (LeetCode 232) на дженериках, обобщённый кэш с TTL и функциональными опциями, шина событий на каналах, сервис по слоям.
---

Решения — в `problems/patterns/` и `examples/patterns/notes/`, проверка: `go test -race ./problems/patterns/... ./examples/patterns/...`.

## Flatten Nested List Iterator

<span class="badge medium">Medium</span> [LeetCode 341. Flatten Nested List Iterator](https://leetcode.com/problems/flatten-nested-list-iterator/) · тема: **iter.Seq, iter.Pull, рекурсия**

Обойдите вложенный список `[1,[4,[6]]]` как плоский: `1, 4, 6`. На LeetCode нужен класс с `Next()` и `HasNext()` и явным стеком. В Go то же самое — рекурсивный генератор `iter.Seq`, а интерфейс в стиле LeetCode получается из него через `iter.Pull`.

<details>
<summary>Решение</summary>

@include problems/patterns/nestediter/solution.go

</details>

`iter.Pull` запускает итератор как сопрограмму и отдаёт пару функций `next` и `stop`. Если обход прерван досрочно, нужно вызвать `stop`, иначе ресурсы итератора не освободятся.

## Implement Queue using Stacks

<span class="badge easy">Easy</span> [LeetCode 232. Implement Queue using Stacks](https://leetcode.com/problems/implement-queue-using-stacks/) · тема: **обобщённые типы, амортизированная сложность**

Очередь из двух стеков. Одна реализация `Queue[T]` работает для любых типов, тесты проверяют `int` и `string`.

<details>
<summary>Решение</summary>

@include problems/patterns/queuestacks/solution.go

</details>

Обратите внимание на строку `s.items[len(s.items)-1] = zero` в `Pop`. Без неё срез продолжает ссылаться на извлечённый объект, и сборщик мусора не может его освободить. В обобщённом коде это особенно важно: `T` может оказаться большой структурой или указателем.

## Обобщённый кэш с TTL

<span class="badge medium">Практика</span> · тема: **дженерики, функциональные опции, внедрение часов, singleflight**

Кэш `Cache[K, V]` с временем жизни записей, ограничением размера и загрузкой при промахе. Требования:

- время берётся из зависимости `Clock`: тест двигает его вручную, без `time.Sleep`;
- если 20 горутин одновременно просят отсутствующий ключ, загрузчик вызывается **один раз**, остальные ждут его результата;
- ошибка загрузки не кэшируется.

<details>
<summary>Решение</summary>

@include problems/patterns/ttlcache/solution.go

</details>

Тот же приём «один запрос на ключ» есть в пакете `golang.org/x/sync/singleflight`. Он защищает базу от «эффекта толпы», когда запись в кэше истекает под нагрузкой.

## Шина событий

<span class="badge medium">Практика</span> · тема: **наблюдатель, каналы, context.AfterFunc**

Шина `Bus[E]`: подписчики получают события через свои каналы. Медленный подписчик не тормозит публикацию: если его буфер полон, событие для него отбрасывается и считается в `Dropped()`. Отписка — функцией или отменой контекста, канал при этом закрывается.

<details>
<summary>Решение</summary>

@include problems/patterns/pubsub/solution.go

</details>

Канал закрывается **под той же блокировкой**, под которой `Publish` в него пишет. Иначе возможна гонка: `Publish` взял подписчика из map, отписка закрыла канал, и запись в закрытый канал вызвала панику. Тест `TestConcurrentPublishAndCancel` с `-race` ловит такие ошибки.

## Сервис по слоям

<span class="badge medium">Практика</span> · тема: **слоистая архитектура, интерфейсы у потребителя**

Разобран в уроке [Слоистая архитектура](/patterns/clean-architecture/). Задания для самостоятельной работы:

1. Добавьте хранилище на PostgreSQL (`pgx`, [модуль 5](/databases/postgres-pgx/)) с теми же методами, что у `memory.Store`, и выбор хранилища по переменной окружения в `main.go`. Сервис и HTTP-слой меняться не должны.
2. Добавьте декоратор `cachedRepo`, который кэширует `Get` в `ttlcache.Cache` и сбрасывает запись при `Delete`.
3. Добавьте второй транспорт: CLI-команду `notes list --user ann`, которая использует тот же `note.Service`.

## Дополнительно

- LeetCode [1472. Design Browser History](https://leetcode.com/problems/design-browser-history/): реализуйте на обобщённом стеке из задачи 232.
- LeetCode [284. Peeking Iterator](https://leetcode.com/problems/peeking-iterator/): обёртка над `iter.Pull`, которая умеет `Peek`.
- Перепишите `Filter` и `Map` из урока про дженерики как **обобщённые методы** Go 1.27 у типа `Stream[T]` и сравните читаемость: `Stream(xs).Filter(even).Map(double)`. Почему `Map` нельзя сделать методом интерфейса?
