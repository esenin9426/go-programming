package main

import (
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	hrefRe = regexp.MustCompile(`href="([^"]+)"`)
	idRe   = regexp.MustCompile(`id="([^"]+)"`)
)

// check собирает сайт во временный каталог и проверяет внутренние ссылки:
// что страница существует и что якорь (#заголовок) есть на этой странице.
// Запускается в CI: битая ссылка — упавшая сборка.
func check(root string) error {
	out, err := os.MkdirTemp("", "site-check-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(out)
	if err := build(root, out); err != nil {
		return err
	}
	ids := map[string]map[string]bool{} // URL страницы → якоря
	links := map[string][]string{}      // URL страницы → ссылки
	err = filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "index.html" {
			return err
		}
		rel, _ := filepath.Rel(out, filepath.Dir(p))
		u := "/"
		if rel != "." {
			u = "/" + filepath.ToSlash(rel) + "/"
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		set := map[string]bool{}
		for _, m := range idRe.FindAllStringSubmatch(string(data), -1) {
			set[html.UnescapeString(m[1])] = true
		}
		ids[u] = set
		for _, m := range hrefRe.FindAllStringSubmatch(string(data), -1) {
			links[u] = append(links[u], html.UnescapeString(m[1]))
		}
		return nil
	})
	if err != nil {
		return err
	}
	total, bad := 0, 0
	for page, hs := range links {
		for _, h := range hs {
			if !strings.HasPrefix(h, "/") && !strings.HasPrefix(h, "#") || strings.HasPrefix(h, "/static/") {
				continue // внешние ссылки и статика
			}
			total++
			p, frag, _ := strings.Cut(h, "#")
			if p == "" {
				p = page
			}
			anchors, ok := ids[p]
			if !ok {
				fmt.Printf("нет страницы: %s → %s\n", page, h)
				bad++
				continue
			}
			if frag != "" {
				f, err := url.PathUnescape(frag)
				if err != nil || !anchors[f] {
					fmt.Printf("нет якоря:   %s → %s\n", page, h)
					bad++
				}
			}
		}
	}
	fmt.Printf("страниц: %d, внутренних ссылок: %d, битых: %d\n", len(ids), total, bad)
	if bad > 0 {
		return fmt.Errorf("найдено битых ссылок: %d", bad)
	}
	return nil
}
