package sqlorder

import (
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestBuildQuery(t *testing.T) {
	tests := []struct {
		in   string
		sql  string
		args []any
	}{
		{"", "SELECT id, name, price FROM products ORDER BY created_at DESC LIMIT 20", nil},
		{"q=чай&min_price=100&sort=-price",
			"SELECT id, name, price FROM products WHERE name ILIKE $1 AND price >= $2 ORDER BY price DESC LIMIT 20",
			[]any{"%чай%", 100}},
		{"max_price=500&min_price=10&sort=name&limit=5",
			"SELECT id, name, price FROM products WHERE price >= $1 AND price <= $2 ORDER BY name ASC LIMIT 5",
			[]any{10, 500}},
		{"q=' OR 1=1 --",
			"SELECT id, name, price FROM products WHERE name ILIKE $1 ORDER BY created_at DESC LIMIT 20",
			[]any{"%' OR 1=1 --%"}},
	}
	for _, tt := range tests {
		v, _ := url.ParseQuery(tt.in)
		sql, args, err := BuildQuery(v)
		if err != nil {
			t.Errorf("%s: %v", tt.in, err)
			continue
		}
		if sql != tt.sql {
			t.Errorf("%s:\n got %s\nwant %s", tt.in, sql, tt.sql)
		}
		if !reflect.DeepEqual(args, tt.args) {
			t.Errorf("%s: args %#v, want %#v", tt.in, args, tt.args)
		}
	}
}

func TestBadParams(t *testing.T) {
	for _, in := range []string{"min_price=abc", "sort=price%3BDROP+TABLE+products", "sort=password", "limit=0", "limit=1000", "limit=x"} {
		v, _ := url.ParseQuery(in)
		sql, _, err := BuildQuery(v)
		if !errors.Is(err, ErrBadParam) {
			t.Errorf("%s: ждали ErrBadParam, получили %v", in, err)
		}
		if strings.Contains(sql, "DROP") {
			t.Errorf("%s: инъекция попала в запрос", in)
		}
	}
}
