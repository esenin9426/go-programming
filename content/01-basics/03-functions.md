---
title: Функции и замыкания
description: Множественный возврат, именованные результаты, вариадики, функции первого класса, замыкания, defer.
---

## Сигнатуры и множественный возврат

```go
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

q, r := divmod(17, 5)
_, r = divmod(9, 4) // ненужное значение — в _
```

Возврат пары `(результат, error)` — главная идиома Go вместо исключений:

```go
func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("port %q: %w", s, err)
	}
	if p < 1 || p > 65535 {
		return 0, fmt.Errorf("port %d out of range", p)
	}
	return p, nil
}
```

### Почему не исключения

Множественный возврат появился в Go в первую очередь ради `(value, error)`. В языках с исключениями ошибка может «вылететь» из любой строки, и по коду не видно, где именно. В Go каждая точка отказа видна: если функция возвращает `error`, вызывающий **обязан** что-то с ней сделать (хотя бы явно проигнорировать через `_`). Цена — многословность `if err != nil`. Подробнее о философии — в уроке [Ошибки, panic и defer](/basics/errors/).

Чего в функциях Go нет: перегрузки (две функции с одним именем), параметров по умолчанию и именованных аргументов при вызове. Вместо них используют разные имена (`strconv.ParseInt` / `ParseFloat`), структуру параметров или функциональные опции (паттерн ниже).

## Именованные результаты

Полезны для документации и вместе с `defer`, но «голый» `return` в длинной функции ухудшает читаемость:

```go
func readConfig(path string) (cfg Config, err error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer func() {
		// defer может изменить именованный результат
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	err = json.NewDecoder(f).Decode(&cfg)
	return cfg, err
}
```

## Вариадические функции

```go
func sum(nums ...int) int { // nums — это []int
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

sum(1, 2, 3)
xs := []int{4, 5}
sum(xs...) // развернуть срез
```

## Функции — значения первого класса

```go
type Handler func(string) error

func apply(xs []int, f func(int) int) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

squares := apply([]int{1, 2, 3}, func(x int) int { return x * x })
```

## Замыкания

Анонимная функция захватывает переменные окружения **по ссылке**:

```go
func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

next := counter()
next() // 1
next() // 2
```

Практическое применение — «функциональные опции», популярный паттерн для конструкторов:

```go
type Server struct {
	addr    string
	timeout time.Duration
}

type Option func(*Server)

func WithTimeout(d time.Duration) Option {
	return func(s *Server) { s.timeout = d }
}

func NewServer(addr string, opts ...Option) *Server {
	s := &Server{addr: addr, timeout: 30 * time.Second} // значения по умолчанию
	for _, o := range opts {
		o(s)
	}
	return s
}

srv := NewServer(":8080", WithTimeout(5*time.Second))
```

### Методы как значения

Метод, привязанный к конкретному объекту, тоже значение-функция:

```go
var buf bytes.Buffer
write := buf.WriteString // метод «запомнил» получателя
write("hello")

handlers := map[string]func(){"start": srv.Start, "stop": srv.Stop}
```

Функции **нельзя сравнивать** между собой (только с `nil`) и нельзя использовать как ключи map.

## defer

`defer` откладывает вызов до выхода из функции. Отложенные вызовы выполняются в порядке **LIFO**, аргументы вычисляются **сразу**:

```go
func trace(name string) func() {
	start := time.Now()
	fmt.Println("enter", name)
	return func() { fmt.Println("exit", name, time.Since(start)) }
}

func work() {
	defer trace("work")() // trace вызывается сейчас, возвращённая функция — при выходе
	for i := range 3 {
		defer fmt.Println(i) // напечатает 2, 1, 0
	}
}
```

Главное применение — освобождение ресурсов рядом с их захватом: `defer f.Close()`, `defer mu.Unlock()`, `defer cancel()`.

> Не используйте `defer` внутри длинного цикла для ресурса на каждую итерацию: всё закроется только при выходе из функции. Вынесите тело цикла в отдельную функцию.

### Как работает defer: три правила

1. **Аргументы вычисляются в момент `defer`, а не при выполнении:**

   ```go
   x := 1
   defer fmt.Println("x =", x) // напечатает 1
   x = 2
   ```

   Чтобы увидеть итоговое значение, откладывают замыкание: `defer func() { fmt.Println(x) }()`.
2. **Порядок LIFO:** последний `defer` выполнится первым. Ресурсы освобождаются в порядке, обратном захвату.
3. **`defer` срабатывает при выходе из функции**, а не из блока `{}` или итерации цикла. Он выполняется и при обычном `return`, и при панике. Именно поэтому `recover` работает только внутри `defer`.

`defer` стоит немного дороже прямого вызова, но с Go 1.14 его стоимость почти нулевая (open-coded defers). Экономить на `defer mu.Unlock()` не нужно.

## Рекурсия

Хвостовая рекурсия не оптимизируется, но стек горутины растёт динамически (до 1 ГБ по умолчанию), так что глубокая рекурсия возможна. Для деревьев и обхода в глубину это нормальный инструмент — см. задачу [LeetCode 104. Maximum Depth of Binary Tree](https://leetcode.com/problems/maximum-depth-of-binary-tree/):

```go
type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

func maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	return 1 + max(maxDepth(root.Left), maxDepth(root.Right))
}
```

## Проверьте себя

```quiz
? Сколько значений может вернуть функция в Go?
- одно
- не больше двух
+ сколько угодно
- одно или ни одного
> Чаще всего это `(результат, error)`.

? Что такое замыкание?
+ функция, которая захватывает переменные из окружающей области видимости
- функция без имени, которая не может обращаться к внешним переменным
- функция, которая закрывает файлы
- метод структуры

? Когда выполняются отложенные (`defer`) вызовы?
- сразу после строки с `defer`
+ при выходе из функции, в обратном порядке
- при завершении программы
- при следующей сборке мусора
> Поэтому `defer f.Close()` ставят сразу после успешного открытия файла.

? Как перехватить `panic`, чтобы программа не упала?
- `try/catch`
+ вызвать `recover()` внутри отложенной функции
- проверить `err != nil`
- никак
```
