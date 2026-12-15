---
title: Практикум: AI
description: Векторный поиск top-K на куче (LeetCode 973), Top K Frequent (LeetCode 347), нарезка текста для RAG, реестр инструментов для агента.
---

Алгоритмическая основа AI-сервисов — это обычные задачи на кучи, хэш-таблицы и строки. Решения — в `problems/ai/`.

## Векторный поиск top-K

<span class="badge medium">Medium</span> [LeetCode 973. K Closest Points to Origin](https://leetcode.com/problems/k-closest-points-to-origin/) · тема: **container/heap, косинусная близость**

Сначала решите задачу 973: найти `k` точек, ближайших к началу координат. Затем примените тот же приём к векторам: функция `TopK(query, docs, k)` возвращает `k` документов с наибольшей косинусной близостью к запросу за O(n log k).

> Подсказка: держите **min-кучу** размера k по «качеству». Новый элемент кладём в кучу; если размер стал k+1 — выбрасываем вершину (худший из лучших).

<details>
<summary>Решение</summary>

@include problems/ai/cosine/solution.go

</details>

## Top K Frequent Elements

<span class="badge medium">Medium</span> [LeetCode 347. Top K Frequent Elements](https://leetcode.com/problems/top-k-frequent-elements/) · тема: **map + bucket sort, дженерики**

Вернуть `k` самых частых элементов. В AI-контексте — самые частые токены/слова/запросы. Требование: быстрее O(n log n).

<details>
<summary>Решение · O(n)</summary>

@include problems/ai/topkfrequent/solution.go

</details>

## Нарезка текста для RAG

<span class="badge easy">Практика</span> · тема: **строки, руны, UTF-8**

`Split(text, size, overlap)` — разбить текст на чанки не длиннее `size` слов с перекрытием `overlap` слов. `Truncate(s, n)` — обрезать строку до `n` символов, не ломая UTF-8 (проверьте на русском тексте!).

<details>
<summary>Решение</summary>

@include problems/ai/chunker/solution.go

</details>

## Реестр инструментов для агента

<span class="badge hard">Практика</span> · тема: **дженерики, json.RawMessage, context, горутины**

Модель присылает вызов инструмента как имя + JSON-аргументы. Нужно:

- описывать инструмент **типизированной** функцией `func(ctx, In) (Out, error)` — аргументы декодируются автоматически;
- вызывать с таймаутом, не оставляя зависших горутин;
- возвращать результат строкой JSON, а ошибку — как текст с флагом `isError` (чтобы модель могла исправиться).

<details>
<summary>Решение</summary>

@include problems/ai/tooldispatch/solution.go

@include problems/ai/tooldispatch/solution_test.go

</details>

Реестр используется в [агенте](/ai/streaming-tools/#tool-calling-модель-вызывает-ваш-код) — `examples/ai/agent`.

## Дополнительно

| Задача | Связь с AI |
|---|---|
| [692. Top K Frequent Words](https://leetcode.com/problems/top-k-frequent-words/) | частотный словарь, куча с составным сравнением |
| [208. Implement Trie](https://leetcode.com/problems/implement-trie-prefix-tree/) | префиксное дерево — основа токенизаторов и автодополнения |
| [139. Word Break](https://leetcode.com/problems/word-break/) | разбиение строки по словарю — идея BPE-токенизации |
| [72. Edit Distance](https://leetcode.com/problems/edit-distance/) | метрики сходства строк для оценки ответов |
| [295. Find Median from Data Stream](https://leetcode.com/problems/find-median-from-data-stream/) | две кучи — медиана задержки LLM в реальном времени |
| [146. LRU Cache](https://leetcode.com/problems/lru-cache/) | кэш ответов модели |

Практика: добавьте в `examples/ai/rag` гибридный поиск — объедините векторный top-K с поиском по ключевым словам через Reciprocal Rank Fusion.
