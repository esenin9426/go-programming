package filter

import (
	"errors"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	tests := []struct {
		name string
		f    Filter
		sql  string
		args []any
	}{
		{"пустой фильтр", Filter{},
			"SELECT id, title FROM notes ORDER BY id LIMIT $1", []any{20}},
		{"тег", Filter{Tag: "go"},
			"SELECT id, title FROM notes WHERE tag = $1 ORDER BY id LIMIT $2", []any{"go", 20}},
		{"всё сразу", Filter{Tag: "go", Search: "каналы", After: 41, Limit: 10},
			"SELECT id, title FROM notes WHERE tag = $1 AND title ILIKE $2 AND id > $3 ORDER BY id LIMIT $4",
			[]any{"go", "%каналы%", int64(41), 10}},
		{"по убыванию с курсором", Filter{After: 100, Order: "-id"},
			"SELECT id, title FROM notes WHERE id < $1 ORDER BY id DESC LIMIT $2", []any{int64(100), 20}},
		{"явный id", Filter{Order: "id", Limit: 5},
			"SELECT id, title FROM notes ORDER BY id LIMIT $1", []any{5}},
		{"лимит сверху", Filter{Limit: 1000},
			"SELECT id, title FROM notes ORDER BY id LIMIT $1", []any{100}},
		{"спецсимволы LIKE", Filter{Search: `50%_off\`},
			"SELECT id, title FROM notes WHERE title ILIKE $1 ORDER BY id LIMIT $2", []any{`%50\%\_off\\%`, 20}},
		{"попытка инъекции остаётся данными", Filter{Tag: "x' OR '1'='1"},
			"SELECT id, title FROM notes WHERE tag = $1 ORDER BY id LIMIT $2", []any{"x' OR '1'='1", 20}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sql, args, err := Build(tt.f)
			if err != nil {
				t.Fatal(err)
			}
			if sql != tt.sql {
				t.Errorf("sql:\n got %s\nwant %s", sql, tt.sql)
			}
			if !reflect.DeepEqual(args, tt.args) {
				t.Errorf("args: got %#v, want %#v", args, tt.args)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	for _, tt := range []struct {
		f    Filter
		want error
	}{
		{Filter{Order: "title"}, ErrBadOrder},
		{Filter{Order: "id; DROP TABLE notes"}, ErrBadOrder},
		{Filter{After: -1}, ErrBadCursor},
		{Filter{Limit: -5}, ErrBadLimit},
	} {
		if _, _, err := Build(tt.f); !errors.Is(err, tt.want) {
			t.Errorf("Build(%+v) = %v, want %v", tt.f, err, tt.want)
		}
	}
}

var placeholder = regexp.MustCompile(`\$(\d+)`)

// Что бы ни ввёл пользователь, текст SQL из него не строится, а
// плейсхолдеры идут подряд и совпадают с числом аргументов.
func FuzzBuild(f *testing.F) {
	f.Add("go", "каналы", int64(1), "-id", 10)
	f.Add("'; DROP TABLE notes; --", `%_\`, int64(0), "", 0)
	f.Fuzz(func(t *testing.T, tag, search string, after int64, order string, limit int) {
		sql, args, err := Build(Filter{Tag: tag, Search: search, After: after, Order: order, Limit: limit})
		if err != nil {
			return
		}
		const template = "SELECT id, title FROM notes WHERE tag = AND title ILIKE id ORDER BY DESC LIMIT"
		for _, v := range []string{tag, search} {
			if len(v) > 3 && strings.Contains(sql, v) && !strings.Contains(template, v) {
				t.Fatalf("значение %q попало в SQL: %s", v, sql)
			}
		}
		ms := placeholder.FindAllStringSubmatch(sql, -1)
		if len(ms) != len(args) {
			t.Fatalf("%d плейсхолдеров, %d аргументов: %s", len(ms), len(args), sql)
		}
		for i, m := range ms {
			if m[1] != strconv.Itoa(i+1) {
				t.Fatalf("плейсхолдеры не по порядку: %s", sql)
			}
		}
		if n, ok := args[len(args)-1].(int); !ok || n < 1 || n > 100 {
			t.Fatalf("последний аргумент — не лимит 1..100: %#v", args[len(args)-1])
		}
	})
}
