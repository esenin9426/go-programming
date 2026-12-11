//go:build !solution

// Упражнение: запрос со фильтрами без SQL-инъекций.
//
// BuildQuery собирает запрос к таблице products по параметрам из URL
// (например, ?q=чай&min_price=100&sort=-price&limit=20):
//
//   - q — подстрока названия: условие `name ILIKE $N`, значение '%' + q + '%';
//   - min_price, max_price — целые числа: `price >= $N`, `price <= $N`;
//   - sort — "price", "name" или "created" (колонка created_at), с минусом
//     впереди — по убыванию (DESC); по умолчанию "created_at DESC";
//   - limit — 1..100, по умолчанию 20.
//
// Значения передаются только через параметры $1, $2, ... в args, а имена
// колонок для ORDER BY — только из белого списка. Некорректный параметр
// (нечисловая цена, неизвестная сортировка, limit вне диапазона) — ошибка
// ErrBadParam (можно обёрнутая).
//
// Формат результата (тест сравнивает строки целиком):
//
//	SELECT id, name, price FROM products WHERE name ILIKE $1 AND price >= $2 ORDER BY price DESC LIMIT 20
//
// Без фильтров — без WHERE. Условия идут в порядке q, min_price, max_price.
package sqlorder

import (
	"errors"
	"net/url"
)

var ErrBadParam = errors.New("некорректный параметр")

func BuildQuery(params url.Values) (query string, args []any, err error) {
	panic("TODO: реализуйте")
}
