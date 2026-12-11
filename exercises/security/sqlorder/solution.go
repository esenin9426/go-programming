//go:build solution

package sqlorder

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

var ErrBadParam = errors.New("некорректный параметр")

var sortColumns = map[string]string{"price": "price", "name": "name", "created": "created_at"}

func BuildQuery(params url.Values) (string, []any, error) {
	var where []string
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if q := params.Get("q"); q != "" {
		add("name ILIKE $%d", "%"+q+"%")
	}
	for _, p := range []struct{ name, cond string }{{"min_price", "price >= $%d"}, {"max_price", "price <= $%d"}} {
		if s := params.Get(p.name); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil {
				return "", nil, fmt.Errorf("%s: %w", p.name, ErrBadParam)
			}
			add(p.cond, n)
		}
	}
	order := "created_at DESC"
	if s := params.Get("sort"); s != "" {
		desc := strings.HasPrefix(s, "-")
		col, ok := sortColumns[strings.TrimPrefix(s, "-")]
		if !ok {
			return "", nil, fmt.Errorf("sort: %w", ErrBadParam)
		}
		order = col + " ASC"
		if desc {
			order = col + " DESC"
		}
	}
	limit := 20
	if s := params.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			return "", nil, fmt.Errorf("limit: %w", ErrBadParam)
		}
		limit = n
	}
	var b strings.Builder
	b.WriteString("SELECT id, name, price FROM products")
	if len(where) > 0 {
		b.WriteString(" WHERE " + strings.Join(where, " AND "))
	}
	fmt.Fprintf(&b, " ORDER BY %s LIMIT %d", order, limit)
	return b.String(), args, nil
}
