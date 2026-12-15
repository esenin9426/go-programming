package report

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "перезаписать golden-файлы в testdata/")

// golden сравнивает got с testdata/<имя теста>.golden.
func golden(t *testing.T, got string) {
	t.Helper()
	path := filepath.Join("testdata", t.Name()+".golden")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("нет эталона (запустите с -update): %v", err)
	}
	if got != string(want) {
		t.Errorf("вывод отличается от %s\n--- получено ---\n%s--- ожидалось ---\n%s", path, got, want)
	}
}

func TestRender(t *testing.T) {
	golden(t, Render([]Result{
		{Package: "app/store", Passed: 12, Elapsed: 340 * time.Millisecond},
		{Package: "app/api", Passed: 30, Failed: 2, Skipped: 1, Elapsed: 1250 * time.Millisecond},
		{Package: "app/очередь", Passed: 7, Skipped: 2, Elapsed: 90 * time.Millisecond},
	}))
}

func TestRenderEmpty(t *testing.T) {
	golden(t, Render(nil))
}

func TestRenderDoesNotSortInput(t *testing.T) {
	in := []Result{{Package: "b"}, {Package: "a"}}
	Render(in)
	if in[0].Package != "b" {
		t.Fatal("Render изменил порядок входного среза")
	}
}
