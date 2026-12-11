package coverage

import (
	"reflect"
	"testing"
)

func TestDrops(t *testing.T) {
	base := map[string]float64{"app/api": 80, "app/db": 70, "app/auth": 90, "app/old": 50, "app/util": 60}
	head := map[string]float64{"app/api": 60, "app/db": 69, "app/auth": 70, "app/util": 58, "app/new": 0, "app/fresh": 40, "app/cli": 0}
	drops, untested := Drops(base, head, 2)
	want := []Drop{
		{Package: "app/api", Base: 80, Head: 60},
		{Package: "app/auth", Base: 90, Head: 70},
	}
	if !reflect.DeepEqual(drops, want) {
		t.Fatalf("drops = %+v, want %+v", drops, want)
	}
	if w := []string{"app/cli", "app/new"}; !reflect.DeepEqual(untested, w) {
		t.Fatalf("untested = %v, want %v", untested, w)
	}
}

func TestNoDrops(t *testing.T) {
	drops, untested := Drops(map[string]float64{"a": 50}, map[string]float64{"a": 55}, 0)
	if len(drops) != 0 || len(untested) != 0 {
		t.Fatalf("drops = %v, untested = %v", drops, untested)
	}
}
