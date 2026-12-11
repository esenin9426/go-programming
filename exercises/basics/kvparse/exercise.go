//go:build !solution

// Упражнение: свои ошибки, errors.Is и errors.As.
//
// Напишите Parse(text string) (map[string]string, error), которая разбирает
// строки вида `ключ = значение`. Пустые строки и строки, начинающиеся с `#`,
// пропускаются; пробелы вокруг ключа и значения обрезаются.
//
// Ошибки:
//
//   - строка без `=` — ErrNoEquals;
//   - пустой ключ — ErrEmptyKey;
//   - повтор ключа — ErrDuplicate.
//
// Каждая ошибка возвращается обёрнутой в *LineError с номером строки
// (нумерация с 1), чтобы вызывающий код мог сделать и
// errors.Is(err, ErrEmptyKey), и errors.As(err, &lineErr). Для этого у
// LineError нужен метод Unwrap.
package kvparse

import (
	"errors"
)

var (
	ErrNoEquals  = errors.New("нет знака =")
	ErrEmptyKey  = errors.New("пустой ключ")
	ErrDuplicate = errors.New("ключ повторяется")
)

type LineError struct {
	Line int
	Err  error
}

func (e *LineError) Error() string {
	panic("TODO: реализуйте")
}

// Допишите метод Unwrap.

func Parse(text string) (map[string]string, error) {
	panic("TODO: реализуйте")
}
