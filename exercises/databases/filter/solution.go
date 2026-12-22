//go:build solution

package filter

import (
	"errors"
	"strconv"
	"strings"
)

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

// likeEscaper экранирует спецсимволы LIKE. Обратная косая черта — первой в
// списке не обязательно: Replacer делает одну замену за проход, без повторной
// обработки уже заменённого.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func Build(f Filter) (string, []any, error) {
	desc := false
	switch f.Order {
	case "", "id":
	case "-id":
		desc = true
	default:
		return "", nil, ErrBadOrder
	}
	if f.After < 0 {
		return "", nil, ErrBadCursor
	}
	limit := f.Limit
	switch {
	case limit < 0:
		return "", nil, ErrBadLimit
	case limit == 0:
		limit = 20
	case limit > 100:
		limit = 100
	}

	var (
		where []string
		args  []any
	)
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	if f.Tag != "" {
		where = append(where, "tag = "+arg(f.Tag))
	}
	if f.Search != "" {
		where = append(where, "title ILIKE "+arg("%"+likeEscaper.Replace(f.Search)+"%"))
	}
	if f.After != 0 {
		op := " > "
		if desc {
			op = " < "
		}
		where = append(where, "id"+op+arg(f.After))
	}

	var b strings.Builder
	b.WriteString("SELECT id, title FROM notes")
	if len(where) > 0 {
		b.WriteString(" WHERE " + strings.Join(where, " AND "))
	}
	b.WriteString(" ORDER BY id")
	if desc {
		b.WriteString(" DESC")
	}
	b.WriteString(" LIMIT " + arg(limit))
	return b.String(), args, nil
}
