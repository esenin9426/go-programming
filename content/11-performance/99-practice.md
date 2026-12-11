---
title: Практикум: производительность
description: Group Anagrams (LeetCode 49) и Longest Substring Without Repeating Characters (LeetCode 3) — два решения с замером, подсчёт частоты слов с оптимизацией по профилю.
---

В каждой задаче два или три решения одной сложности по O-нотации, но с разной реальной скоростью. Сначала решите задачу сами, затем напишите бенчмарк и сравните со своим решением.

```bash
go test -race ./problems/performance/...
go test -run '^$' -bench . -benchmem ./problems/performance/...
```

Цифры ниже сняты на ноутбуке с Intel Core i7 (12 потоков); на вашей машине они будут другими, но соотношение сохранится.

## Group Anagrams

<span class="badge medium">Medium</span> [LeetCode 49. Group Anagrams](https://leetcode.com/problems/group-anagrams/) · тема: **ключи map, массивы как значения**

Сгруппируйте слова-анаграммы: `["eat","tea","tan","ate","nat","bat"]` → `[["bat"],["nat","tan"],["ate","eat","tea"]]`.

Обычное решение сортирует буквы каждого слова и использует результат как ключ. Особенность Go: **массив сравним и может быть ключом map**. Ключ `[26]byte` из счётчиков букв не требует ни сортировки, ни строк.

```text
BenchmarkBySort-12      750   1593750 ns/op    718447 B/op   14017 allocs/op
BenchmarkByCount-12    1341    882922 ns/op   1330523 B/op    4030 allocs/op
```

Почти вдвое быстрее и в 3,5 раза меньше аллокаций, но байт выделяется больше: ключ в 26 байт крупнее короткой строки, и map занимает больше памяти. Хороший пример того, почему смотрят на все столбцы.

<details>
<summary>Решение</summary>

@include problems/performance/groupanagrams/solution.go

</details>

## Longest Substring Without Repeating Characters

<span class="badge medium">Medium</span> [LeetCode 3. Longest Substring Without Repeating Characters](https://leetcode.com/problems/longest-substring-without-repeating-characters/) · тема: **скользящее окно, массив вместо map**

Найдите длину самой длинной подстроки без повторяющихся символов: `"abcabcbb"` → `3`.

Алгоритм — скользящее окно, O(n) в обоих решениях. Разница только в том, где хранить «последнюю позицию символа»:

```text
BenchmarkWithMap-12        297   4029114 ns/op   4456 B/op   9 allocs/op
BenchmarkWithArray-12    15152     79109 ns/op      0 B/op   0 allocs/op
```

Массив на 256 элементов вместо map — **в 50 раз быстрее**: ни хэширования, ни аллокаций, весь массив помещается в кэш процессора. Когда ключи — небольшие целые числа (байты, буквы, коды состояний), массив почти всегда лучше map. Решение покрыто фаззинг-тестом, который проверяет, что обе версии всегда дают одинаковый ответ.

<details>
<summary>Решение</summary>

@include problems/performance/longestsubstr/solution.go

</details>

## Подсчёт частоты слов

<span class="badge medium">Практика</span> · тема: **профилирование, аллокации, Unicode**

Посчитайте, сколько раз встречается каждое слово в большом тексте (регистр не важен, слово — последовательность букв любого алфавита). Похожая задача — [LeetCode 192. Word Frequency](https://leetcode.com/problems/word-frequency/), там её решают командами bash.

Три версии на 2 МБ русско-английского текста:

```text
BenchmarkNaive-12          30   37166762 ns/op    56.43 MB/s   17390573 B/op      68 allocs/op
BenchmarkStreaming-12      31   37089635 ns/op    56.54 MB/s    6988985 B/op   19010 allocs/op
BenchmarkFast-12          100   11463107 ns/op   182.95 MB/s    1127662 B/op     611 allocs/op
```

- **Naive** читает весь файл в память и делает с ним три копии: `string(data)`, `strings.ToLower`, срез слов.
- **Streaming** читает построчно, поэтому памяти нужно меньше, но скорость та же: узкое место не в чтении.
- **Fast** — результат профилирования, пошаговый разбор — в [уроке про pprof](/performance/pprof/#разбор-на-примере). Быстрая ветка для латиницы и кириллицы вместо `unicode.IsLetter` и `map[string]*int`, чтобы не создавать строку на каждое слово.

<details>
<summary>Решение</summary>

@include problems/performance/wordfreq/solution.go

</details>

## Дополнительно

- **Распараллельте подсчёт слов**: разбейте файл на куски по границам строк, считайте в N горутинах в свои map и слейте результаты. Измерьте ускорение на 1, 2, 4, 8 горутинах. Почему оно не линейное? (Подсказка: снимите профиль и посмотрите на слияние map и на GC.)
- **Профиль чужого кода**: возьмите любое решение из практикумов курса, напишите для него бенчмарк, снимите CPU-профиль и найдите самую дорогую строку.
- LeetCode [146. LRU Cache](https://leetcode.com/problems/lru-cache/) из [модуля 1](/basics/practice/#lru-cache): напишите параллельный бенчмарк (`b.RunParallel`) для версии с мьютексом и посмотрите профиль `mutex`.
