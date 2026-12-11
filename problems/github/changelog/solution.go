// Package changelog — заметки к релизу из сообщений коммитов в формате
// Conventional Commits:
//
//	feat(api): поиск заметок        → «Новое»
//	fix: утечка горутин в воркере   → «Исправления»
//	perf: кэш шаблонов              → «Производительность»
//	feat!: новый формат токенов     → «Несовместимые изменения» (и «Новое»)
//	docs/chore/test/ci/refactor     → не попадают в заметки
//
// Тело коммита с "BREAKING CHANGE:" — тоже несовместимое изменение. По
// заметкам выбирают следующую версию: несовместимое → major, feat → minor,
// иначе patch. GoReleaser и release-please делают то же самое.
package changelog

import (
	"fmt"
	"regexp"
	"strings"
)

type Commit struct {
	Hash, Message string
}

type Entry struct {
	Scope, Text, Hash string
	Breaking          bool
}

type Notes struct {
	Features, Fixes, Perf, Breaking []Entry
}

// header: тип(область)!: описание
var header = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?(!)?: (.+)$`)

func Build(commits []Commit) Notes {
	var n Notes
	for _, c := range commits {
		subject, body, _ := strings.Cut(c.Message, "\n")
		m := header.FindStringSubmatch(strings.TrimSpace(subject))
		if m == nil {
			continue // не по формату — пропускаем (или проверяем в CI и не пускаем)
		}
		typ := strings.ToLower(m[1])
		e := Entry{Scope: m[2], Text: m[4], Hash: shortHash(c.Hash),
			Breaking: m[3] == "!" || strings.Contains(body, "BREAKING CHANGE:")}
		if e.Breaking {
			n.Breaking = append(n.Breaking, e)
		}
		switch typ {
		case "feat":
			n.Features = append(n.Features, e)
		case "fix":
			n.Fixes = append(n.Fixes, e)
		case "perf":
			n.Perf = append(n.Perf, e)
		}
	}
	return n
}

func shortHash(h string) string { return h[:min(7, len(h))] }

// NextVersion повышает версию vX.Y.Z по правилам SemVer. Для v0 несовместимые
// изменения повышают minor: до v1 API считается нестабильным.
func NextVersion(current string, n Notes) (string, error) {
	var major, minor, patch int
	if _, err := fmt.Sscanf(current, "v%d.%d.%d", &major, &minor, &patch); err != nil {
		return "", fmt.Errorf("changelog: версия %q: %w", current, err)
	}
	switch {
	case len(n.Breaking) > 0 && major > 0:
		major, minor, patch = major+1, 0, 0
	case len(n.Breaking) > 0 || len(n.Features) > 0:
		minor, patch = minor+1, 0
	case len(n.Fixes) > 0 || len(n.Perf) > 0:
		patch++
	default:
		return current, nil // нечего выпускать
	}
	return fmt.Sprintf("v%d.%d.%d", major, minor, patch), nil
}

// Markdown — текст заметок к релизу.
func (n Notes) Markdown() string {
	var b strings.Builder
	section := func(title string, es []Entry) {
		if len(es) == 0 {
			return
		}
		fmt.Fprintf(&b, "## %s\n\n", title)
		for _, e := range es {
			if e.Scope != "" {
				fmt.Fprintf(&b, "- **%s:** %s (%s)\n", e.Scope, e.Text, e.Hash)
			} else {
				fmt.Fprintf(&b, "- %s (%s)\n", e.Text, e.Hash)
			}
		}
		b.WriteString("\n")
	}
	section("Несовместимые изменения", n.Breaking)
	section("Новое", n.Features)
	section("Исправления", n.Fixes)
	section("Производительность", n.Perf)
	return strings.TrimSpace(b.String()) + "\n"
}
