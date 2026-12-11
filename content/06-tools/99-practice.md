---
title: Практикум: утилиты
description: Find Duplicate File in System (LeetCode 609), Simplify Path (LeetCode 71), атомарная запись файла, параллельный подсчёт размера каталога, утилита поиска дубликатов.
---

Решения — в `problems/tools/`, проверка: `go test -race ./problems/tools/...`. Тесты работают с настоящей файловой системой через `t.TempDir()`: каталог создаётся для теста и удаляется после него.

## Find Duplicate File in System

<span class="badge medium">Medium</span> [LeetCode 609. Find Duplicate File in System](https://leetcode.com/problems/find-duplicate-file-in-system/) · тема: **map, разбор строк**

Дан список строк `"root/a 1.txt(abcd) 2.txt(efgh)"`: каталог и файлы с содержимым в скобках. Верните группы путей к файлам с одинаковым содержимым.

<details>
<summary>Решение</summary>

@include problems/tools/dupfiles/solution.go

</details>

На собеседовании после этой задачи обычно спрашивают продолжение: «а если файлы настоящие и большие?». Ответ — утилита ниже.

## Утилита: поиск дубликатов файлов

<span class="badge medium">Практика</span> · тема: **filepath.WalkDir, конвейер, пул воркеров, crypto/sha256**

Та же задача на настоящем диске. Читать все файлы целиком дорого, поэтому:

1. сначала группируем по **размеру** — файлы разного размера не совпадают, и большинство отсеивается без чтения;
2. кандидатов хэшируем SHA-256 потоково (`io.Copy` в хэш: память не зависит от размера файла) пулом воркеров по числу ядер;
3. группируем по хэшу.

@include examples/tools/dupfind/main.go

```bash
go run ./examples/tools/dupfind ~/Downloads
```

```text
1.9 МБ × 2
    /tmp/dup/a/big2
    /tmp/dup/big1
6 Б × 2
    /tmp/dup/a/1.txt
    /tmp/dup/a/b/2.txt

групп: 2, можно освободить: 1.9 МБ
```

Доработки на выбор: сначала сравнивать хэш первых 4 КБ и только потом всего файла; флаг `-json` для вывода в машиночитаемом формате; флаг `-delete` с подтверждением, который оставляет по одному файлу из группы.

## Simplify Path

<span class="badge medium">Medium</span> [LeetCode 71. Simplify Path](https://leetcode.com/problems/simplify-path/) · тема: **стек**

Приведите абсолютный Unix-путь к каноническому виду: `"/home//foo/../bar/./"` → `"/home/bar"`. Тест сверяет решение со стандартной функцией `path.Clean`, которая делает то же самое (и умеет относительные пути).

<details>
<summary>Решение</summary>

@include problems/tools/simplifypath/solution.go

</details>

## Атомарная запись файла

<span class="badge medium">Практика</span> · тема: **os, fsync, rename**

Напишите `WriteFile(path, data, perm)`, после которой на диске всегда либо старая версия файла, либо новая, но никогда не половина. Требования:

- при любой ошибке не оставлять временных файлов;
- параллельный читатель никогда не видит смесь версий (тест проверяет это на 200 чтениях во время непрерывной перезаписи файла в 1 МБ);
- права нового файла — `perm`.

<details>
<summary>Решение</summary>

@include problems/tools/atomicwrite/solution.go

</details>

## Параллельный подсчёт размера каталога

<span class="badge medium">Практика</span> · тема: **горутины, семафор, атомики**

Посчитайте суммарный размер файлов в дереве каталогов (как `du -s`), обходя подкаталоги параллельно, но держа открытыми не больше `limit` каталогов одновременно. Подвох: если держать слот семафора, пока запускаются дочерние горутины, на глубоком дереве с маленьким `limit` все слоты займут родители, которые ждут детей, — **deadlock**. Тест запускает обход с `limit = 2`.

```text
BenchmarkSize-12              171    7163460 ns/op    (параллельно, 16 каталогов одновременно)
BenchmarkSizeSequential-12     32   35755996 ns/op    (filepath.WalkDir)
```

В 5 раз быстрее на дереве из 781 каталога: пока одна горутина ждёт ответа файловой системы, другие работают.

<details>
<summary>Решение</summary>

@include problems/tools/dirsize/solution.go

</details>

## Дополнительно

- **`mytool --version`**: добавьте к любой утилите курса вывод версии из `debug.ReadBuildInfo` и соберите её под Linux, Windows и macOS одной командой (или через `goreleaser release --snapshot`).
- **Свой `tree`**: утилита, рисующая дерево каталогов с размерами, с флагом глубины и игнорированием `.git` и `node_modules`.
- **Наблюдатель за файлами**: перезапускать команду при изменении `.go`-файлов в каталоге (библиотека `fsnotify/fsnotify`), с задержкой (debounce), чтобы серия сохранений давала один перезапуск.
- LeetCode [588. Design In-Memory File System](https://leetcode.com/problems/design-in-memory-file-system/) (Premium): дерево каталогов в памяти; сравните со стандартным `testing/fstest.MapFS`.
