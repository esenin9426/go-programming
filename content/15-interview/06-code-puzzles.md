---
title: Что выведет код?
description: 16 классических задач «что выведет код» с собеседований по Go — срезы, defer, замыкания, интерфейсы, строки, каналы, map.
---

Попробуйте ответить сами, прежде чем раскрыть ответ. Ещё лучше — сначала ответить, потом запустить фрагмент через `go run`. Все ответы проверены на Go 1.27.

## 1. append и общий массив

```go
a := []int{1, 2, 3}
b := a[:2]
b = append(b, 99)
fmt.Println(a, b)
```

<details>
<summary>Ответ</summary>

`[1 2 99] [1 2 99]`

У `b` длина 2, а ёмкость 3: ей хватает места в общем массиве. `append` записывает 99 на место `a[2]`, новый массив не выделяется.

</details>

## 2. Два append к одному срезу

```go
x := make([]int, 3, 4)
x2 := append(x, 1)
x3 := append(x, 2)
fmt.Println(x2[3], x3[3])
```

<details>
<summary>Ответ</summary>

`2 2`

Оба `append` пишут в один и тот же свободный слот `x[3]` общего массива: второй вызов перезаписывает первый. `x2` и `x3` смотрят в одну память.

</details>

## 3. Подсрез и ёмкость

```go
y := []int{1, 2, 3, 4, 5}
z := y[1:3]
fmt.Println(len(z), cap(z))
z = append(z, 100)
fmt.Println(y)
```

<details>
<summary>Ответ</summary>

`2 4`, затем `[1 2 3 100 5]`

Ёмкость подсреза — от его начала до конца исходного массива (5 − 1 = 4). `append` перезаписывает `y[3]`. Чтобы этого избежать, ограничьте ёмкость: `y[1:3:3]`.

</details>

## 4. Массив и срез в функции

```go
func change(arr [3]int, s []int) { arr[0] = 9; s[0] = 9 }

arr := [3]int{1, 2, 3}
sl := []int{1, 2, 3}
change(arr, sl)
fmt.Println(arr, sl)
```

<details>
<summary>Ответ</summary>

`[1 2 3] [9 2 3]`

Массив — значение и копируется целиком. Срез копирует только заголовок, а элементы общие.

</details>

## 5. nil-интерфейс

```go
type MyErr struct{}

func (*MyErr) Error() string { return "my" }

func f() error {
	var p *MyErr
	return p
}

fmt.Println(f() == nil)
```

<details>
<summary>Ответ</summary>

`false`

В интерфейсе `error` лежит пара (тип `*MyErr`, значение `nil`). Интерфейс равен `nil`, только когда пусты оба поля. Нужно писать `return nil`.

</details>

## 6. defer в цикле

```go
for i := 0; i < 3; i++ {
	defer fmt.Print(i)
}
```

<details>
<summary>Ответ</summary>

`210`

Отложенные вызовы выполняются в обратном порядке (LIFO), а аргумент `i` вычисляется в момент `defer`.

</details>

## 7. defer и именованный результат

```go
func g() (x int) {
	defer func() { x++ }()
	return 5
}

fmt.Println(g())
```

<details>
<summary>Ответ</summary>

`6`

`return 5` сначала присваивает `x = 5`, затем выполняются `defer`, и только потом функция возвращается. Замыкание меняет именованный результат.

</details>

## 8. Замыкания в цикле

```go
var fs []func()
for i := 0; i < 3; i++ {
	fs = append(fs, func() { fmt.Print(i) })
}
for _, fn := range fs {
	fn()
}
```

<details>
<summary>Ответ</summary>

`012` (Go 1.22+)

С Go 1.22 у каждой итерации своя переменная `i`. В старых версиях все замыкания видели одну переменную, и вывод был `333`. Этот вопрос до сих пор задают, чтобы проверить, знаете ли вы об изменении.

</details>

## 9. Значение метода

```go
type T struct{ n int }

func (t T) Print() { fmt.Println(t.n) }

t := T{1}
fn := t.Print
t.n = 2
fn()
```

<details>
<summary>Ответ</summary>

`1`

Получатель по значению копируется в момент создания `t.Print`. С получателем `*T` вывод был бы `2`.

</details>

## 10. Длина строки

```go
s := "привет"
fmt.Println(len(s), utf8.RuneCountInString(s), s[0])
```

<details>
<summary>Ответ</summary>

`12 6 208`

`len` считает байты: каждая кириллическая буква в UTF-8 занимает 2 байта. `s[0]` — первый байт буквы «п», а не символ.

</details>

## 11. range по строке

```go
for i, r := range "aё!" {
	fmt.Print(i, string(r), " ")
}
```

<details>
<summary>Ответ</summary>

`0a 1ё 3! `

`range` по строке выдаёт руны, а индекс — номер **байта**, с которого руна начинается. «ё» занимает байты 1 и 2.

</details>

## 12. Закрытый канал

```go
ch := make(chan int, 2)
ch <- 1
close(ch)
v1 := <-ch
v2, ok := <-ch
fmt.Println(v1, v2, ok)
```

<details>
<summary>Ответ</summary>

`1 0 false`

Из закрытого канала сначала дочитываются оставшиеся значения, потом сразу возвращается нулевое значение с `ok == false`.

</details>

## 13. Небуферизованный канал в main

```go
ch := make(chan int)
ch <- 1
fmt.Println(<-ch)
```

<details>
<summary>Ответ</summary>

`fatal error: all goroutines are asleep - deadlock!`

Отправка в небуферизованный канал ждёт получателя, а получить некому: единственная горутина заблокирована. С `make(chan int, 1)` код напечатал бы `1`.

</details>

## 14. nil-map

```go
var m map[string]int
fmt.Println(m["a"], len(m))
m["a"] = 1
```

<details>
<summary>Ответ</summary>

`0 0`, затем `panic: assignment to entry in nil map`

Чтение из nil-map безопасно и возвращает нулевое значение, запись вызывает панику. Map нужно создать: `make(map[string]int)`.

</details>

## 15. Переполнение

```go
var u uint8 = 0
u--
fmt.Println(u, -7/2, -7%2)
```

<details>
<summary>Ответ</summary>

`255 -3 -1`

Переполнение беззнакового числа заворачивается по модулю 256, паники нет. Целочисленное деление округляет к нулю, остаток берёт знак делимого.

</details>

## 16. append к значению map

```go
m := map[string][]int{}
m["a"] = append(m["a"], 1)
fmt.Println(m)
```

<details>
<summary>Ответ</summary>

`map[a:[1]]`

Отсутствующий ключ возвращает nil-срез, а `append` к nil-срезу работает. Это обычная идиома группировки.

</details>
