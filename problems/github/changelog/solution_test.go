package changelog

import "testing"

var commits = []Commit{
	{"a1b2c3d4e5", "feat(api): поиск заметок"},
	{"b2c3d4e5f6", "fix: утечка горутин в воркере"},
	{"c3d4e5f6a7", "docs: README"},
	{"d4e5f6a7b8", "perf(render): кэш шаблонов"},
	{"e5f6a7b8c9", "просто коммит без формата"},
	{"f6a7b8c9d0", "feat!: новый формат токенов"},
	{"0a1b2c3d4e", "refactor(auth): вынести проверку\n\nBREAKING CHANGE: убран заголовок X-User"},
}

func TestBuild(t *testing.T) {
	n := Build(commits)
	if len(n.Features) != 2 || len(n.Fixes) != 1 || len(n.Perf) != 1 || len(n.Breaking) != 2 {
		t.Fatalf("%+v", n)
	}
	want := `## Несовместимые изменения

- новый формат токенов (f6a7b8c)
- **auth:** вынести проверку (0a1b2c3)

## Новое

- **api:** поиск заметок (a1b2c3d)
- новый формат токенов (f6a7b8c)

## Исправления

- утечка горутин в воркере (b2c3d4e)

## Производительность

- **render:** кэш шаблонов (d4e5f6a)
`
	if got := n.Markdown(); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNextVersion(t *testing.T) {
	for _, tt := range []struct {
		cur     string
		commits []Commit
		want    string
	}{
		{"v1.4.2", commits, "v2.0.0"},
		{"v0.4.2", commits, "v0.5.0"},
		{"v1.4.2", []Commit{{"x", "feat: a"}, {"y", "fix: b"}}, "v1.5.0"},
		{"v1.4.2", []Commit{{"y", "fix: b"}}, "v1.4.3"},
		{"v1.4.2", []Commit{{"z", "docs: c"}}, "v1.4.2"},
	} {
		got, err := NextVersion(tt.cur, Build(tt.commits))
		if err != nil || got != tt.want {
			t.Errorf("%s: %s, %v; want %s", tt.cur, got, err, tt.want)
		}
	}
	if _, err := NextVersion("1.2", Notes{}); err == nil {
		t.Fatal("ждали ошибку")
	}
}
