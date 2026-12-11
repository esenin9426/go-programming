package atomicwrite

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestWriteFile(t *testing.T) {
	dir := t.TempDir() // удалится автоматически после теста
	p := filepath.Join(dir, "config.json")
	if err := WriteFile(p, []byte(`{"v":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(p, []byte(`{"v":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != `{"v":2}` {
		t.Fatalf("содержимое %q", got)
	}
	fi, _ := os.Stat(p)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("права %v", fi.Mode().Perm())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("остались временные файлы: %v", entries)
	}
}

func TestReadersNeverSeePartialFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "data")
	a := make([]byte, 1<<20)
	b := make([]byte, 1<<20)
	for i := range b {
		b[i] = 1
	}
	if err := WriteFile(p, a, 0o644); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Go(func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			data := a
			if i%2 == 1 {
				data = b
			}
			if err := WriteFile(p, data, 0o644); err != nil {
				t.Error(err)
				return
			}
		}
	})
	for range 200 {
		got, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1<<20 || got[0] != got[len(got)-1] {
			t.Fatal("читатель увидел смесь старой и новой версии")
		}
	}
	close(stop)
	wg.Wait()
}

func TestNoGarbageOnError(t *testing.T) {
	dir := t.TempDir()
	// Путь — существующий каталог: rename поверх каталога не удастся.
	target := filepath.Join(dir, "sub")
	os.Mkdir(target, 0o755)
	os.WriteFile(filepath.Join(target, "x"), nil, 0o644)
	if err := WriteFile(target, []byte("x"), 0o644); err == nil {
		t.Fatal("ждали ошибку")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("остался мусор: %v", entries)
	}
}
