package tinyurl

import "testing"

func TestCodec(t *testing.T) {
	c := Constructor()
	long := "https://leetcode.com/problems/design-tinyurl"
	short := c.Encode(long)
	if got := c.Decode(short); got != long {
		t.Fatalf("Decode(%q) = %q", short, got)
	}
	if c.Encode(long) != short {
		t.Fatal("same URL should get same code")
	}
	if base62(61) != "Z" || base62(62) != "10" {
		t.Fatal("base62 broken")
	}
}
