package dupfiles

import (
	"reflect"
	"testing"
)

func TestFindDuplicate(t *testing.T) {
	in := []string{"root/a 1.txt(abcd) 2.txt(efgh)", "root/c 3.txt(abcd)", "root/c/d 4.txt(efgh)", "root 4.txt(efgh)"}
	want := [][]string{
		{"root/a/1.txt", "root/c/3.txt"},
		{"root/a/2.txt", "root/c/d/4.txt", "root/4.txt"},
	}
	if got := FindDuplicate(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := FindDuplicate([]string{"root/a 1.txt(x)", "root/b 2.txt(y)"}); got != nil {
		t.Fatalf("дубликатов нет, получили %v", got)
	}
}
