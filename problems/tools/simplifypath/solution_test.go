package simplifypath

import (
	"path"
	"testing"
)

func TestSimplifyPath(t *testing.T) {
	tests := map[string]string{
		"/home/":                           "/home",
		"/home//foo/":                      "/home/foo",
		"/home/user/Documents/../Pictures": "/home/user/Pictures",
		"/../":                             "/",
		"/.../a/../b/c/../d/./":            "/.../b/d",
		"/a/./b/../../c/":                  "/c",
	}
	for in, want := range tests {
		if got := SimplifyPath(in); got != want {
			t.Errorf("SimplifyPath(%q) = %q, want %q", in, got, want)
		}
		// Для абсолютных путей стандартная библиотека даёт тот же ответ.
		if got := path.Clean(in); got != want {
			t.Errorf("path.Clean(%q) = %q, want %q", in, got, want)
		}
	}
	// Отличие: path.Clean работает и с относительными путями и сохраняет ведущие "..".
	if got := path.Clean("../a/./b"); got != "../a/b" {
		t.Errorf("path.Clean = %q", got)
	}
}
