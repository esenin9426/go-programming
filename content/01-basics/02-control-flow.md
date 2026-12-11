---
title: Управляющие конструкции
description: if, for во всех формах, switch, break/continue с метками, goto.
---

## if

Скобки вокруг условия не пишутся, фигурные — обязательны. Можно объявить переменную, видимую только внутри `if/else`:

```go
if v, err := strconv.Atoi(s); err != nil {
	return fmt.Errorf("parse %q: %w", s, err)
} else if v < 0 {
	return errors.New("negative")
}
```

Идиома Go — **ранний выход**: обработали ошибку и вернулись, «счастливый путь» идёт без отступа.

## for — единственный цикл

```go
for i := 0; i < 10; i++ { }     // классический
for n < 100 { n *= 2 }          // как while
for { break }                   // бесконечный
for i := range 10 { }           // по числам 0..9 (Go 1.22+)
for i, v := range slice { }     // индекс и копия элемента
for k, v := range m { }         // map — порядок случайный!
for i, r := range "строка" { }  // руны
for v := range ch { }           // пока канал не закрыт
for v := range seq { }          // итератор-функция (Go 1.23+)
```

С Go 1.22 переменные цикла создаются **заново на каждой итерации**, поэтому замыкания в горутинах захватывают правильное значение. Старый баг `for _, v := range xs { go func(){ use(v) }() }` больше не существует.

### Ловушки range

**Значение в `range` — копия элемента.** Изменение копии не меняет срез:

```go
pts := []Point{{1, 1}, {2, 2}}
for _, p := range pts {
	p.X = 99 // меняем копию — pts не изменится
}
for i := range pts {
	pts[i].X = 99 // так правильно
}
```

Для больших структур копирование ещё и стоит времени. Поэтому по `[]BigStruct` часто ходят по индексу или хранят `[]*BigStruct`.

**Выражение `range` вычисляется один раз.** `for i := range s` по срезу, который растёт внутри цикла, пройдёт только по исходной длине. Удаление ключей из map во время `range` по ней разрешено и безопасно, а вот добавленные в цикле ключи могут попасть или не попасть в обход.

## switch

`break` не нужен — case не «проваливается». Если провал нужен, пишут `fallthrough` (редко).

```go
switch day {
case "сб", "вс":
	fmt.Println("выходной")
default:
	fmt.Println("рабочий")
}

// switch без выражения — цепочка if-else
switch {
case score >= 90:
	grade = "A"
case score >= 75:
	grade = "B"
default:
	grade = "C"
}
```

### Чем switch в Go отличается от C и Java

- **Нет «проваливания»** в следующий `case`: `break` писать не нужно. Если провал нужен, пишут явное `fallthrough` (бывает редко).
- **`case` может перечислять значения** (`case "сб", "вс":`) и содержать **любые выражения**, а не только константы.
- **Значения в `case` не обязаны быть константами** и проверяются сверху вниз до первого совпадения.
- **`switch x := v.(type)`** — переключение по типу значения в интерфейсе (разбор в уроке про интерфейсы).

## Метки, break и continue

`break` внутри `select` или `switch` выходит только из них. Чтобы выйти из внешнего цикла, нужна метка:

```go
outer:
	for _, row := range grid {
		for _, cell := range row {
			if cell == target {
				break outer
			}
		}
	}
```

Это особенно частая ловушка в цикле с `select` — вернёмся к ней в модуле про каналы.

## Задача на закрепление

Напишите FizzBuzz для 1..100, используя `switch` без выражения. Затем решите [LeetCode 412. Fizz Buzz](https://leetcode.com/problems/fizz-buzz/) на Go.

<details>
<summary>Решение</summary>

```go
func fizzBuzz(n int) []string {
	out := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			out = append(out, "FizzBuzz")
		case i%3 == 0:
			out = append(out, "Fizz")
		case i%5 == 0:
			out = append(out, "Buzz")
		default:
			out = append(out, strconv.Itoa(i))
		}
	}
	return out
}
```

</details>

## Проверьте себя

```quiz
? Что выведет код?
~~~go
switch 1 {
case 1:
	fmt.Print("one ")
case 2:
	fmt.Print("two")
}
~~~
+ `one `
- `one two`
- ничего
- ошибку компиляции
> В Go `case` не проваливается в следующий без явного `fallthrough`.

? Как записать цикл «пока условие истинно»?
- `while ok { ... }`
+ `for ok { ... }`
- `loop ok { ... }`
- `do { ... } while ok`
> В Go один цикл — `for`.

? Что напечатает программа с Go 1.22+?
~~~go
var fs []func() int
for i := 0; i < 3; i++ {
	fs = append(fs, func() int { return i })
}
fmt.Println(fs[0](), fs[1](), fs[2]())
~~~
+ `0 1 2`
- `3 3 3`
- `2 2 2`
- ошибку компиляции
> С Go 1.22 переменная цикла создаётся заново на каждой итерации.

? Что делает `for i := range 3`?
+ перебирает `0, 1, 2`
- перебирает `1, 2, 3`
- ошибка компиляции
- выполняет тело 3 раза, но `i` всегда `0`
```
