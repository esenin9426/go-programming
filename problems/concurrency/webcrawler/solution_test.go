package webcrawler

import (
	"slices"
	"testing"
)

type fakeParser map[string][]string

func (f fakeParser) GetUrls(u string) []string { return f[u] }

func TestCrawl(t *testing.T) {
	p := fakeParser{
		"http://news.yahoo.com":              {"http://news.yahoo.com/news/topics/", "http://news.yahoo.com/news"},
		"http://news.yahoo.com/news/topics/": {"http://news.yahoo.com/news", "http://news.yahoo.com/news/sports"},
		"http://news.yahoo.com/news":         {"http://news.google.com"},
		"http://news.yahoo.com/news/sports":  {"http://news.yahoo.com"},
	}
	got := Crawl("http://news.yahoo.com/news/topics/", p)
	slices.Sort(got)
	want := []string{"http://news.yahoo.com", "http://news.yahoo.com/news", "http://news.yahoo.com/news/sports", "http://news.yahoo.com/news/topics/"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}
