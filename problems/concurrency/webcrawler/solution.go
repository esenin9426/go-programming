// Package webcrawler — LeetCode 1242. Web Crawler Multithreaded.
package webcrawler

import (
	"net/url"
	"sync"
)

// HtmlParser — интерфейс из условия задачи.
type HtmlParser interface {
	GetUrls(url string) []string
}

// Crawl обходит все страницы того же хоста, что и startUrl, параллельно.
// visited под мьютексом, WaitGroup ждёт все горутины, семафор ограничивает
// число одновременных запросов.
func Crawl(startUrl string, parser HtmlParser) []string {
	host := hostname(startUrl)
	var (
		mu      sync.Mutex
		visited = map[string]bool{startUrl: true}
		wg      sync.WaitGroup
		sem     = make(chan struct{}, 8)
	)
	var visit func(u string)
	visit = func(u string) {
		sem <- struct{}{}
		links := parser.GetUrls(u)
		<-sem
		for _, next := range links {
			if hostname(next) != host {
				continue
			}
			mu.Lock()
			seen := visited[next]
			visited[next] = true
			mu.Unlock()
			if !seen {
				wg.Go(func() { visit(next) })
			}
		}
	}
	wg.Go(func() { visit(startUrl) })
	wg.Wait()

	out := make([]string, 0, len(visited))
	for u := range visited {
		out = append(out, u)
	}
	return out
}

func hostname(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}
