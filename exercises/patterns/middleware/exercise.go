//go:build !solution

// Упражнение: декораторы для HTTP.
//
// Реализуйте:
//
//   - Chain(h, mws...) — применяет middleware так, что первый в списке
//     выполняется первым (самый внешний);
//   - Recover — перехватывает панику обработчика и отвечает 500 с текстом
//     "внутренняя ошибка", вместо того чтобы обрывать соединение;
//   - RequestID — берёт ID из заголовка X-Request-ID или, если его нет,
//     генерирует (любая непустая строка, уникальная для запроса), кладёт в
//     контекст запроса и в заголовок ответа X-Request-ID. Достать ID из
//     контекста можно функцией IDFrom(ctx).
package middleware

import (
	"context"
	"net/http"
)

type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, mws ...Middleware) http.Handler {
	panic("TODO: реализуйте")
}

func Recover(next http.Handler) http.Handler {
	panic("TODO: реализуйте")
}

func RequestID(next http.Handler) http.Handler {
	panic("TODO: реализуйте")
}

func IDFrom(ctx context.Context) string {
	panic("TODO: реализуйте")
}
