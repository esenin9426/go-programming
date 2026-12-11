package walkfs

import (
	"maps"
	"testing"
	"testing/fstest"
)

func file(n int) *fstest.MapFile { return &fstest.MapFile{Data: make([]byte, n)} }

func TestSizeByExt(t *testing.T) {
	fsys := fstest.MapFS{
		"main.go":         file(100),
		"internal/a/a.go": file(50),
		"README.md":       file(30),
		"docs/guide.md":   file(20),
		"Makefile":        file(7),
		".git/config":     file(1000),
		".github/ci.yml":  file(1000),
		"vendor/x/x.go":   file(1000),
		"web/vendor.go":   file(5), // файл, а не каталог vendor
		"assets/.keep":    file(3),
	}
	got, err := SizeByExt(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{".go": 155, ".md": 50, "": 7, ".keep": 3}
	if !maps.Equal(got, want) {
		t.Fatalf("SizeByExt = %v, want %v", got, want)
	}
}

func TestEmpty(t *testing.T) {
	got, err := SizeByExt(fstest.MapFS{})
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}
