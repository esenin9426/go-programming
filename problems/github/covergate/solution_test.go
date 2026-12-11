package covergate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const profile = `mode: atomic
example.com/app/a/a.go:3.10,5.2 2 1
example.com/app/a/a.go:7.10,9.2 2 0
example.com/app/b/b.go:3.10,5.2 6 3
example.com/app/a/a.go:7.10,9.2 2 4
`

func TestParse(t *testing.T) {
	total, pkgs, err := Parse(strings.NewReader(profile))
	if err != nil {
		t.Fatal(err)
	}
	// Блок a.go:7 встретился дважды: 0 и 4 — покрыт. Итого 10 из 10.
	if total.Statements != 10 || total.Hit != 10 {
		t.Fatalf("%+v", total)
	}
	if len(pkgs) != 2 || pkgs[0].Path != "example.com/app/a" || pkgs[0].Statements != 4 {
		t.Fatalf("%+v", pkgs)
	}
}

func TestCheckThreshold(t *testing.T) {
	p := "mode: set\nx/y.go:1.1,2.2 3 1\nx/y.go:3.1,4.2 1 0\n" // 75%
	if _, _, err := Check(strings.NewReader(p), 70); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Check(strings.NewReader(p), 80); err == nil {
		t.Fatal("75% < 80% — ждали ошибку")
	}
	if _, _, err := Parse(strings.NewReader("garbage")); err == nil {
		t.Fatal("ждали ошибку формата")
	}
}

// Сверка с `go tool cover -func` на настоящем профиле этого пакета.
func TestMatchesGoToolCover(t *testing.T) {
	if testing.Short() || os.Getenv("COVERGATE_INNER") != "" {
		t.Skip()
	}
	out := filepath.Join(t.TempDir(), "cover.out")
	cmd := exec.Command("go", "test", "-run", "TestParse|TestCheckThreshold", "-coverprofile="+out, ".")
	cmd.Env = append(os.Environ(), "COVERGATE_INNER=1")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	f, _ := os.Open(out)
	defer f.Close()
	total, _, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := exec.Command("go", "tool", "cover", "-func="+out).Output()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	last := strings.Fields(lines[len(lines)-1]) // total: (statements) 87.5%
	want := last[len(last)-1]
	if got := formatFloat(total.Percent()) + "%"; got != want {
		t.Fatalf("наш итог %s, go tool cover %s", got, want)
	}
}
