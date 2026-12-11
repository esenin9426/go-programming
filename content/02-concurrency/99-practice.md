---
title: Практикум: конкурентность
description: Задачи раздела Concurrency LeetCode (1114–1242) и практические задачи — пул воркеров и rate limiter — с решениями на Go.
---

Здесь все задачи раздела [Concurrency на LeetCode](https://leetcode.com/problemset/concurrency/) плюс две практические задачи из реальной разработки. Решения проверены `go test -race ./problems/concurrency/...`.

> Если в редакторе задачи на LeetCode нет Go, решайте локально: сигнатуры повторяют условие, а тесты проверяют порядок вывода при случайном запуске горутин. Задачи 1188 и 1242 на LeetCode доступны по подписке Premium, условие приведено ниже.

## Print in Order

<span class="badge easy">Easy</span> [LeetCode 1114. Print in Order](https://leetcode.com/problems/print-in-order/) · тема: **закрытие канала как сигнал**

Три горутины вызывают `First`, `Second`, `Third` в произвольном порядке. Вывод всегда должен быть `firstsecondthird`.

<details>
<summary>Решение</summary>

@include problems/concurrency/printinorder/solution.go

Тест запускает вызовы во всех порядках:

@include problems/concurrency/printinorder/solution_test.go

</details>

## Print FooBar Alternately

<span class="badge medium">Medium</span> [LeetCode 1115. Print FooBar Alternately](https://leetcode.com/problems/print-foobar-alternately/) · тема: **передача хода через каналы**

Две горутины: одна печатает `foo` n раз, другая `bar` n раз. Вывод: `foobarfoobar…`.

<details>
<summary>Решение</summary>

@include problems/concurrency/foobar/solution.go

</details>

## Print Zero Even Odd

<span class="badge medium">Medium</span> [LeetCode 1116. Print Zero Even Odd](https://leetcode.com/problems/print-zero-even-odd/) · тема: **координация трёх горутин**

Для `n = 5` вывести `0102030405`: горутина Zero печатает нули, Even — чётные, Odd — нечётные.

<details>
<summary>Решение</summary>

@include problems/concurrency/zeroevenodd/solution.go

</details>

## Fizz Buzz Multithreaded

<span class="badge medium">Medium</span> [LeetCode 1195. Fizz Buzz Multithreaded](https://leetcode.com/problems/fizz-buzz-multithreaded/) · тема: **sync.Cond**

Четыре горутины совместно печатают последовательность FizzBuzz от 1 до n, каждая — только «свои» элементы.

> Подсказка: общий счётчик `cur` под мьютексом; каждая горутина ждёт, пока `cur` станет «её» числом. На каналах тоже можно — попробуйте оба варианта.

<details>
<summary>Решение на sync.Cond</summary>

@include problems/concurrency/fizzbuzz/solution.go

</details>

## Building H2O

<span class="badge medium">Medium</span> [LeetCode 1117. Building H2O](https://leetcode.com/problems/building-h2o/) · тема: **семафоры + барьер**

Горутины-атомы водорода и кислорода приходят в случайном порядке. Выпускать их нужно тройками: каждая тройка — ровно 2 H и 1 O.

<details>
<summary>Решение</summary>

Семафоры (каналы ёмкости 2 и 1) пропускают нужный состав, барьер на `sync.Cond` ждёт, пока соберётся вся молекула, и только потом освобождает места.

@include problems/concurrency/h2o/solution.go

</details>

## The Dining Philosophers

<span class="badge medium">Medium</span> [LeetCode 1226. The Dining Philosophers](https://leetcode.com/problems/the-dining-philosophers/) · тема: **deadlock и порядок блокировок**

Пять философов, пять вилок, каждому нужно две. Реализуйте `WantsToEat` без взаимной блокировки.

<details>
<summary>Решение</summary>

@include problems/concurrency/philosophers/solution.go

</details>

## Bounded Blocking Queue

<span class="badge medium">Medium</span> [LeetCode 1188. Design Bounded Blocking Queue](https://leetcode.com/problems/design-bounded-blocking-queue/) (Premium) · тема: **буферизованный канал**

Очередь ограниченной ёмкости: `Enqueue` блокируется, когда очередь полна, `Dequeue` — когда пуста, `Size` возвращает число элементов. Безопасна для многих производителей и потребителей.

<details>
<summary>Решение</summary>

В Go это три строки — буферизованный канал и есть такая очередь. На собеседовании попросят сделать на `Mutex` + `Cond`: попробуйте как упражнение.

@include problems/concurrency/boundedqueue/solution.go

</details>

## Web Crawler Multithreaded

<span class="badge medium">Medium</span> [LeetCode 1242. Web Crawler Multithreaded](https://leetcode.com/problems/web-crawler-multithreaded/) (Premium) · тема: **WaitGroup, мьютекс, семафор**

Дан стартовый URL и `HtmlParser.GetUrls(url)` (медленный, блокирующий). Обойдите параллельно все страницы **того же хоста**, каждую ровно один раз, и верните список.

<details>
<summary>Решение</summary>

@include problems/concurrency/webcrawler/solution.go

</details>

## Worker pool

<span class="badge medium">Практика</span> · тема: **дженерики + context + WaitGroup**

Напишите `Map[In, Out](ctx, n, jobs, fn)`: обработать задачи не более чем в `n` горутинах, вернуть результаты **в исходном порядке**, при первой ошибке остановить остальную работу и вернуть эту ошибку, уважать отмену внешнего `ctx`.

<details>
<summary>Решение</summary>

@include problems/concurrency/workerpool/solution.go

@include problems/concurrency/workerpool/solution_test.go

</details>

## Rate limiter

<span class="badge hard">Практика</span> · тема: **мьютекс, таймеры, тестирование времени**

Реализуйте token bucket: `Allow()` без блокировки, `Wait(ctx)` с ожиданием токена или отмены. Время должно подменяться в тестах.

<details>
<summary>Решение</summary>

@include problems/concurrency/ratelimiter/solution.go

</details>

## Дополнительно

- [1279. Traffic Light Controlled Intersection](https://leetcode.com/problems/traffic-light-controlled-intersection/) (Premium) — мьютекс и состояние.
- Реализуйте `BoundedBlockingQueue` на `sync.Mutex` + два `sync.Cond` (notFull, notEmpty).
- Перепишите `FizzBuzz` на каналах, без `sync.Cond`.
- Добавьте в `Crawl` поддержку `context.Context` и таймаут на каждую страницу.
