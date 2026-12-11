//go:build !solution

// Упражнение: JSON-обработчик.
//
// Реализуйте Handler — HTTP-обработчик POST /sum:
//
//   - тело запроса: {"numbers": [1, 2, 3]}; ответ 200 с телом {"sum": 6}
//     и заголовком Content-Type: application/json;
//   - метод не POST → 405 и заголовок Allow: POST;
//   - некорректный JSON, неизвестные поля или пустой список → 400 с телом
//     {"error": "текст ошибки"};
//   - тело больше 1 МБ → 413 (используйте http.MaxBytesReader и
//     errors.As с *http.MaxBytesError).
package jsonapi

import "net/http"

func Handler() http.Handler {
	panic("TODO: реализуйте")
}
