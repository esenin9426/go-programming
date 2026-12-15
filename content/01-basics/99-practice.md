---
title: Практикум: основы
description: 8 задач LeetCode на срезы, map, строки, структуры, указатели, container/list и дженерики.
---

Решайте задачи по порядку: каждая тренирует конкретную тему модуля. Сначала попробуйте сами, затем откройте решение. Все решения лежат в `problems/basics/` и проверяются `go test ./problems/basics/...`.

## Two Sum

<span class="badge easy">Easy</span> [LeetCode 1. Two Sum](https://leetcode.com/problems/two-sum/) · тема: **map**

Дан массив `nums` и число `target`. Верните индексы двух элементов, сумма которых равна `target`. Ровно одно решение существует, элемент нельзя использовать дважды.

> Подсказка: перебор пар — O(n²). Что нужно знать о уже просмотренных элементах, чтобы для текущего найти пару за O(1)?

<details>
<summary>Решение · O(n)</summary>

@include problems/basics/twosum/solution.go

</details>

## Valid Parentheses

<span class="badge easy">Easy</span> [LeetCode 20. Valid Parentheses](https://leetcode.com/problems/valid-parentheses/) · тема: **срез как стек, руны**

Строка из `()[]{}`. Проверьте, что скобки корректно закрываются в правильном порядке.

<details>
<summary>Решение · O(n)</summary>

@include problems/basics/validparens/solution.go

</details>

## Roman to Integer

<span class="badge easy">Easy</span> [LeetCode 13. Roman to Integer](https://leetcode.com/problems/roman-to-integer/) · тема: **строки и байты, массивы**

Переведите римское число в целое. `IV = 4`, `IX = 9`, `MCMXCIV = 1994`.

<details>
<summary>Решение · O(n)</summary>

Таблица `[256]int` индексируется байтом — быстрее map и без аллокаций.

@include problems/basics/romantoint/solution.go

</details>

## Group Anagrams

<span class="badge medium">Medium</span> [LeetCode 49. Group Anagrams](https://leetcode.com/problems/group-anagrams/) · тема: **map с ключом-массивом**

Сгруппируйте слова, являющиеся анаграммами друг друга.

> Подсказка: какой ключ одинаков у всех анаграмм? Отсортированная строка подойдёт (O(k log k)), но счётчик букв быстрее.

<details>
<summary>Решение · O(n·k)</summary>

@include problems/basics/groupanagrams/solution.go

</details>

## Reverse Linked List

<span class="badge easy">Easy</span> [LeetCode 206. Reverse Linked List](https://leetcode.com/problems/reverse-linked-list/) · тема: **структуры и указатели**

<details>
<summary>Решение · O(n) время, O(1) память</summary>

@include problems/basics/reverselist/solution.go

</details>

## Min Stack

<span class="badge medium">Medium</span> [LeetCode 155. Min Stack](https://leetcode.com/problems/min-stack/) · тема: **методы с получателем-указателем**

Стек с операциями `Push`, `Pop`, `Top` и `GetMin` — все за O(1).

<details>
<summary>Решение</summary>

@include problems/basics/minstack/solution.go

</details>

## LRU Cache

<span class="badge medium">Medium</span> [LeetCode 146. LRU Cache](https://leetcode.com/problems/lru-cache/) · тема: **композиция map + container/list, приведение типов**

Кэш ёмкости `capacity`: `Get` и `Put` за O(1), при переполнении вытесняется давно не использованный ключ. Классика собеседований — и реальная структура, которая пригодится для кэша ответов LLM в модуле 15.

<details>
<summary>Решение</summary>

@include problems/basics/lrucache/solution.go

</details>

## Binary Search (обобщённый)

<span class="badge easy">Easy</span> [LeetCode 704. Binary Search](https://leetcode.com/problems/binary-search/) · тема: **дженерики, cmp.Ordered**

Решите задачу для `[]int`, а затем обобщите на любой упорядоченный тип.

<details>
<summary>Решение · O(log n)</summary>

@include problems/basics/binarysearch/solution.go

</details>

## Дополнительно

Ещё задачи на темы модуля, решения — по аналогии:

| Задача | Тема |
|---|---|
| [242. Valid Anagram](https://leetcode.com/problems/valid-anagram/) | map / массив счётчиков |
| [217. Contains Duplicate](https://leetcode.com/problems/contains-duplicate/) | множество на map |
| [88. Merge Sorted Array](https://leetcode.com/problems/merge-sorted-array/) | срезы, два указателя с конца |
| [14. Longest Common Prefix](https://leetcode.com/problems/longest-common-prefix/) | строки |
| [21. Merge Two Sorted Lists](https://leetcode.com/problems/merge-two-sorted-lists/) | указатели |
| [232. Implement Queue using Stacks](https://leetcode.com/problems/implement-queue-using-stacks/) | структуры и методы |
| [380. Insert Delete GetRandom O(1)](https://leetcode.com/problems/insert-delete-getrandom-o1/) | срез + map |
