---
title: Практикум: тестирование
description: Design Hit Counter (LeetCode 362) с фальшивым временем synctest, Min Stack (LeetCode 155) с дифференциальным фаззингом, Valid Parentheses (LeetCode 20) с тестами свойств, debounce на таймерах, отчёт с golden-файлами.
---

Решения — в `problems/testing/`, проверка: `go test -race ./problems/testing/...`. В этом практикуме важны не только решения, но и **тесты к ним**: они показывают приёмы модуля на настоящих задачах. Попробуйте сначала написать тесты сами, а потом сравните.

## Design Hit Counter

<span class="badge medium">Medium</span> [LeetCode 362. Design Hit Counter](https://leetcode.com/problems/design-hit-counter/) · тема: **кольцевой буфер, synctest**

Сколько обращений было за последние 300 секунд. В версии LeetCode время — параметр, и тест прост. В версии для сервиса (`Window`) время берётся из `time.Now()`. Тест проходит 6 минут фальшивого времени внутри `synctest.Test` и выполняется мгновенно, без изменения кода и без внедрённых часов. Ещё один тест проверяет `Window` под `-race` из 50 горутин.

<details>
<summary>Решение</summary>

@include problems/testing/hitcounter/solution.go

</details>

<details>
<summary>Тесты</summary>

@include problems/testing/hitcounter/solution_test.go

</details>

## Min Stack

<span class="badge medium">Medium</span> [LeetCode 155. Min Stack](https://leetcode.com/problems/min-stack/) · тема: **стек, дифференциальный фаззинг**

`Push`, `Pop`, `Top` и `GetMin` за O(1): рядом с каждым элементом хранится минимум на момент добавления. Тест — фаззинг против наивного стека, где минимум ищется перебором: байты фаззера превращаются в последовательность операций, и после каждой результаты сравниваются. Тесты разобраны в [уроке про фаззинг](/testing/fuzzing/#дифференциальный-фаззинг).

```bash
go test -run '^$' -fuzz FuzzAgainstNaive -fuzztime 30s ./problems/testing/minstack
```

<details>
<summary>Решение</summary>

@include problems/testing/minstack/solution.go

</details>

## Valid Parentheses

<span class="badge easy">Easy</span> [LeetCode 20. Valid Parentheses](https://leetcode.com/problems/valid-parentheses/) · тема: **стек, тесты свойств**

Решение — стек открывающих скобок. Интереснее тесты: фаззер строит из байтов заведомо правильную скобочную строку и проверяет свойства. Построенная строка валидна, обёрнутая в скобки и повторённая — тоже, а без любого одного символа — нет. Второй фаззинг-тест проверяет, что результат не зависит от вида скобок.

<details>
<summary>Решение и тесты</summary>

@include problems/testing/validparens/solution.go

@include problems/testing/validparens/solution_test.go

</details>

## Debounce

<span class="badge medium">Практика</span> · тема: **time.AfterFunc, мьютекс, synctest**

Вызвать функцию один раз, когда события затихли на заданное время: сохранение настроек, перестройка индекса, одно уведомление вместо сотни. `Flush` выполняет отложенный вызов немедленно (при завершении программы), `Stop` отменяет его. Тесты проверяют поведение с точностью до миллисекунды фальшивого времени, и ни одного `time.Sleep` в реальном времени.

<details>
<summary>Решение</summary>

@include problems/testing/debounce/solution.go

</details>

<details>
<summary>Тесты</summary>

@include problems/testing/debounce/solution_test.go

</details>

## Отчёт и golden-файлы

<span class="badge easy">Практика</span> · тема: **форматирование, golden-файлы, -update**

Таблица результатов тестов по пакетам: сначала упавшие, затем по имени, колонки выровнены с учётом кириллицы (`utf8.RuneCountInString`, а не `len`). Тест сравнивает вывод с `testdata/TestRender.golden`, флаг `-update` перезаписывает эталон.

<details>
<summary>Решение</summary>

@include problems/testing/report/solution.go

</details>

Эталон:

@include problems/testing/report/testdata/TestRender.golden text

## Упражнения

@exercise testing/heartbeat

@exercise testing/rle

## Дополнительно

- **Найдите ошибку фаззером.** Сломайте `MinStack.Push` (например, сравнение `<` на `>`) и запустите фаззинг: сколько секунд понадобится, какой вход он сохранит в `testdata/fuzz/`?
- **Покрытие без тестов.** Соберите `examples/tools/dupfind` с `-cover`, запустите несколько раз на разных каталогах с `GOCOVERDIR` и посмотрите, какие ветки не выполнились (`go tool covdata textfmt` → `go tool cover -html`).
- **Утечка горутины.** Напишите тест в `synctest.Test`, который запускает воркер и «забывает» его остановить, и посмотрите на сообщение о дедлоке. Затем исправьте через `t.Context()`.
