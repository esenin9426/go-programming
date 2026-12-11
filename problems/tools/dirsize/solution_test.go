package dirsize

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// tree создаёт дерево каталогов глубиной depth, по width подкаталогов и
// по 3 файла на уровне.
func tree(t testing.TB, dir string, depth, width int) {
	for i := range 3 {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%d", i)), make([]byte, 100), 0o644)
	}
	if depth == 0 {
		return
	}
	for i := range width {
		sub := filepath.Join(dir, fmt.Sprintf("d%d", i))
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		tree(t, sub, depth-1, width)
	}
}

func TestSizeMatchesSequential(t *testing.T) {
	root := t.TempDir()
	tree(t, root, 4, 3) // 1+3+9+27+81 = 121 каталог, 363 файла
	want, err := SizeSequential(root)
	if err != nil {
		t.Fatal(err)
	}
	got := Size(context.Background(), root, 2) // маленький лимит — проверка на deadlock
	if got.Bytes != want.Bytes || got.Files != want.Files || got.Dirs != want.Dirs {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if want.Dirs != 121 || want.Files != 363 || want.Bytes != 36300 {
		t.Fatalf("неожиданное дерево: %+v", want)
	}
}

func TestMissingDir(t *testing.T) {
	got := Size(context.Background(), filepath.Join(t.TempDir(), "нет"), 4)
	if len(got.Errors) != 1 {
		t.Fatalf("ждали одну ошибку, получили %v", got.Errors)
	}
}

func BenchmarkSize(b *testing.B) {
	root := b.TempDir()
	tree(b, root, 4, 5)
	for b.Loop() {
		Size(context.Background(), root, 16)
	}
}

func BenchmarkSizeSequential(b *testing.B) {
	root := b.TempDir()
	tree(b, root, 4, 5)
	for b.Loop() {
		SizeSequential(root)
	}
}
