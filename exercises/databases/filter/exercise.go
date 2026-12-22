//go:build !solution

// Упражнение: безопасный построитель запроса со списком заметок.
//
// Build собирает SQL для pgx из фильтра. Значения пользователя никогда не
// попадают в текст SQL — только в args, под плейсхолдерами $1, $2, … по порядку.
// Имена столбцов и направление сортировки нельзя передать плейсхолдером,
// поэтому их выбирают из белого списка.
//
// Формат результата (тесты сравнивают строку целиком):
//
//	SELECT id, title FROM notes[ WHERE усл1 AND усл2 ...] ORDER BY id[ DESC] LIMIT $n
//
// Условия добавляются в таком порядке и только если заданы:
//
//	Tag != ""     → tag = $k
//	Search != ""  → title ILIKE $k, аргумент — "%" + Search + "%", где символы
//	                \ % _ экранированы обратной косой чертой (\\, \%, \_)
//	After != 0    → id > $k (при Order "-id" — id < $k): keyset-пагинация
//
// Order: "" или "id" — по возрастанию, "-id" — по убыванию, иначе ErrBadOrder.
// After < 0 — ErrBadCursor. Limit: 0 → 20, больше 100 → 100, меньше 0 → ErrBadLimit.
// LIMIT всегда передаётся последним аргументом (int).
package filter

import "errors"

var (
	ErrBadOrder  = errors.New("filter: недопустимая сортировка")
	ErrBadCursor = errors.New("filter: неверный курсор")
	ErrBadLimit  = errors.New("filter: неверный лимит")
)

type Filter struct {
	Tag    string
	Search string
	After  int64
	Order  string
	Limit  int
}

func Build(f Filter) (sql string, args []any, err error) {
	panic("TODO: реализуйте")
}
