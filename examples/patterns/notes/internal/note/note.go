// Package note — предметная область: заметки и правила работы с ними.
// Пакет не знает ни про HTTP, ни про базу данных.
package note

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type Note struct {
	ID        int64
	Owner     string
	Title     string
	Body      string
	CreatedAt time.Time
}

// Ошибки предметной области. Транспорт (HTTP, gRPC) сам решает, какой код
// ответа им соответствует.
var (
	ErrNotFound  = errors.New("заметка не найдена")
	ErrForbidden = errors.New("нет доступа к заметке")
)

// ValidationError — ошибка входных данных с указанием поля.
type ValidationError struct {
	Field, Msg string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

// Validate проверяет заголовок и текст. Правила живут здесь, а не в
// обработчике HTTP: их же должен соблюдать и CLI, и gRPC, и импорт.
func Validate(title, body string) error {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		return &ValidationError{"title", "не может быть пустым"}
	case utf8.RuneCountInString(title) > 100:
		return &ValidationError{"title", "не длиннее 100 символов"}
	case utf8.RuneCountInString(body) > 10_000:
		return &ValidationError{"body", "не длиннее 10 000 символов"}
	}
	return nil
}
