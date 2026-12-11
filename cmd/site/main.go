// Команда site собирает учебный сайт из Markdown-файлов в content/.
//
//	go run ./cmd/site serve            # локальный сервер на :8080, пересборка на каждый запрос
//	go run ./cmd/site build -out public # статическая сборка
//	go run ./cmd/site check             # сборка и проверка внутренних ссылок
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

// Page — урок (или страница модуля).
type Page struct {
	Title       string
	Description string
	Slug        string
	URL         string
	Order       int
	Body        template.HTML
	Module      *Module
	Prev, Next  *Page
}

// Module — раздел курса (каталог в content/).
type Module struct {
	Title       string
	Description string
	Slug        string
	URL         string
	Order       int
	Index       *Page
	Pages       []*Page
}

type Site struct {
	Modules []*Module
	Home    *Page
}

var (
	orderPrefix = regexp.MustCompile(`^(\d+)-(.*)$`)
	includeLine = regexp.MustCompile(`(?m)^@include[ \t]+(\S+)(?:[ \t]+(\S+))?[ \t]*$`)
	quizBlock   = regexp.MustCompile("(?ms)^```quiz[ \t]*\n(.*?)^```[ \t]*$")
	exerciseRe  = regexp.MustCompile(`(?m)^@exercise[ \t]+(\S+)[ \t]*$`)
	md          = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			),
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
	)
)

func splitOrder(name string) (int, string) {
	m := orderPrefix.FindStringSubmatch(name)
	if m == nil {
		return 1 << 20, name
	}
	var n int
	_, _ = fmt.Sscanf(m[1], "%d", &n) // формат гарантирован регулярным выражением
	return n, m[2]
}

// parseFrontMatter разбирает простой блок `key: value` между строками `---`.
func parseFrontMatter(src []byte) (map[string]string, []byte) {
	meta := map[string]string{}
	s := string(src)
	if !strings.HasPrefix(s, "---\n") {
		return meta, src
	}
	end := strings.Index(s[4:], "\n---\n")
	if end < 0 {
		return meta, src
	}
	for _, line := range strings.Split(s[4:4+end], "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok {
			meta[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	return meta, []byte(s[4+end+5:])
}

// expandIncludes заменяет строки `@include path [lang]` содержимым файла в блоке кода.
// Так решения задач живут в problems/ и проверяются `go test ./...`.
func expandIncludes(root string, src []byte) ([]byte, error) {
	var err error
	out := includeLine.ReplaceAllFunc(src, func(m []byte) []byte {
		sub := includeLine.FindSubmatch(m)
		p := string(sub[1])
		lang := string(sub[2])
		if lang == "" {
			lang = strings.TrimPrefix(filepath.Ext(p), ".")
			if lang == "mod" {
				lang = "go"
			}
		}
		data, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			err = fmt.Errorf("include %s: %w", p, e)
			return m
		}
		var b bytes.Buffer
		fmt.Fprintf(&b, "<div class=\"src\">📄 <code>%s</code></div>\n\n````%s\n%s````", p, lang, ensureNL(string(data)))
		return b.Bytes()
	})
	return out, err
}

func ensureNL(s string) string {
	if strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}

// headingIDs генерирует якоря заголовков в стиле GitHub, сохраняя кириллицу:
// «Pipeline (конвейер)» → «pipeline-конвейер». Стандартный генератор goldmark
// выбрасывает не-ASCII символы.
type headingIDs struct{ seen map[string]int }

func newHeadingIDs() *headingIDs { return &headingIDs{seen: map[string]int{}} }

func (h *headingIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	var b strings.Builder
	for _, r := range strings.ToLower(string(value)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
		case r == ' ' || r == '-':
			b.WriteByte('-')
		}
	}
	id := b.String()
	if id == "" {
		id = "section"
	}
	if n := h.seen[id]; n > 0 {
		h.seen[id] = n + 1
		id = fmt.Sprintf("%s-%d", id, n)
	} else {
		h.seen[id] = 1
	}
	return []byte(id)
}

func (h *headingIDs) Put(value []byte) { h.seen[string(value)]++ }

func renderFile(root, file string) (map[string]string, template.HTML, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return nil, "", err
	}
	meta, body := parseFrontMatter(src)
	body, err = expandIncludes(root, body)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", file, err)
	}
	body, widgets, err := extractWidgets(root, body)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", file, err)
	}
	var buf bytes.Buffer
	pctx := parser.NewContext(parser.WithIDs(newHeadingIDs()))
	if err := md.Convert(body, &buf, parser.WithContext(pctx)); err != nil {
		return nil, "", err
	}
	html := buf.String()
	for i, w := range widgets {
		html = strings.Replace(html, widgetMark(i), w, 1)
	}
	return meta, template.HTML(html), nil //nolint:gosec // HTML собран из Markdown курса, а не из пользовательского ввода
}

func loadSite(root string) (*Site, error) {
	contentDir := filepath.Join(root, "content")
	site := &Site{}
	meta, body, err := renderFile(root, filepath.Join(contentDir, "index.md"))
	if err != nil {
		return nil, err
	}
	site.Home = &Page{Title: meta["title"], Description: meta["description"], URL: "/", Body: body}

	entries, err := os.ReadDir(contentDir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		order, slug := splitOrder(e.Name())
		mod := &Module{Slug: slug, Order: order, URL: "/" + slug + "/"}
		dir := filepath.Join(contentDir, e.Name())
		files, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			if f.IsDir() || filepath.Ext(f.Name()) != ".md" {
				continue
			}
			meta, body, err := renderFile(root, filepath.Join(dir, f.Name()))
			if err != nil {
				return nil, err
			}
			if f.Name() == "_index.md" {
				mod.Title, mod.Description = meta["title"], meta["description"]
				mod.Index = &Page{Title: meta["title"], Description: meta["description"], URL: mod.URL, Body: body, Module: mod}
				continue
			}
			po, ps := splitOrder(strings.TrimSuffix(f.Name(), ".md"))
			mod.Pages = append(mod.Pages, &Page{
				Title: meta["title"], Description: meta["description"],
				Slug: ps, Order: po, URL: mod.URL + ps + "/", Body: body, Module: mod,
			})
		}
		if mod.Index == nil {
			return nil, fmt.Errorf("%s: нет _index.md", dir)
		}
		sort.Slice(mod.Pages, func(i, j int) bool { return mod.Pages[i].Order < mod.Pages[j].Order })
		site.Modules = append(site.Modules, mod)
	}
	sort.Slice(site.Modules, func(i, j int) bool { return site.Modules[i].Order < site.Modules[j].Order })

	// Сквозная цепочка «назад / вперёд»: модуль → его уроки → следующий модуль.
	var seq []*Page
	for _, m := range site.Modules {
		seq = append(seq, m.Index)
		seq = append(seq, m.Pages...)
	}
	for i, p := range seq {
		if i > 0 {
			p.Prev = seq[i-1]
		}
		if i+1 < len(seq) {
			p.Next = seq[i+1]
		}
	}
	if len(seq) > 0 {
		site.Home.Next = seq[0]
	}
	return site, nil
}

type view struct {
	Site *Site
	Page *Page
}

func loadTemplate(root string) (*template.Template, error) {
	return template.ParseFiles(filepath.Join(root, "templates", "layout.html"))
}

func (s *Site) allPages() []*Page {
	pages := []*Page{s.Home}
	for _, m := range s.Modules {
		pages = append(pages, m.Index)
		pages = append(pages, m.Pages...)
	}
	return pages
}

func chromaCSS() ([]byte, error) {
	var b bytes.Buffer
	f := chromahtml.New(chromahtml.WithClasses(true))
	if err := f.WriteCSS(&b, styles.Get("github")); err != nil {
		return nil, err
	}
	// В тёмной теме сначала сбрасываем цвета светлой: в github-dark описаны
	// не все классы токенов, и без сброса часть кода остаётся тёмной на тёмном.
	b.WriteString("@media (prefers-color-scheme: dark) {\n.chroma [class] { color: inherit; background-color: transparent; font-weight: inherit; }\n")
	if err := f.WriteCSS(&b, styles.Get("github-dark")); err != nil {
		return nil, err
	}
	b.WriteString("}\n")
	return b.Bytes(), nil
}

func build(root, out string) error {
	site, err := loadSite(root)
	if err != nil {
		return err
	}
	tpl, err := loadTemplate(root)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	for _, p := range site.allPages() {
		dir := filepath.Join(out, filepath.FromSlash(p.URL))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		var b bytes.Buffer
		if err := tpl.Execute(&b, view{site, p}); err != nil {
			return fmt.Errorf("%s: %w", p.URL, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "index.html"), b.Bytes(), 0o644); err != nil {
			return err
		}
	}
	staticOut := filepath.Join(out, "static")
	if err := os.MkdirAll(staticOut, 0o755); err != nil {
		return err
	}
	css, err := chromaCSS()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(staticOut, "chroma.css"), css, 0o644); err != nil {
		return err
	}
	files, _ := filepath.Glob(filepath.Join(root, "static", "*"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(staticOut, filepath.Base(f)), data, 0o644); err != nil {
			return err
		}
	}
	log.Printf("собрано страниц: %d → %s", len(site.allPages()), out)
	return nil
}

func serve(root, addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/static/chroma.css", func(w http.ResponseWriter, r *http.Request) {
		css, err := chromaCSS()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Write(css)
	})
	// Результаты `go run ./cmd/check`: страницы упражнений показывают статус.
	mux.HandleFunc("/progress.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join(root, ".cache", "progress.json"))
	})
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join(root, "static")))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Пересобираем на каждый запрос: правишь .md — обновляешь страницу.
		site, err := loadSite(root)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tpl, err := loadTemplate(root)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		want := path.Clean(r.URL.Path)
		if want != "/" {
			want += "/"
		}
		for _, p := range site.allPages() {
			if p.URL == want {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if err := tpl.Execute(w, view{site, p}); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
				return
			}
		}
		http.NotFound(w, r)
	})
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			return fmt.Errorf("порт %s уже занят — скорее всего, сайт уже запущен в другом терминале "+
				"(посмотреть: lsof -nP -iTCP%s -sTCP:LISTEN) или запустите на другом порту: -addr :8081", addr, addr)
		}
		return err
	}
	log.Printf("курс доступен на http://localhost%s", addr)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(ln)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: site serve [-addr :8080] | site build [-out public] | site check")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	root := fs.String("root", ".", "корень проекта")
	addr := fs.String("addr", ":8080", "адрес сервера")
	out := fs.String("out", "public", "каталог сборки")
	_ = fs.Parse(os.Args[2:]) // ExitOnError: при ошибке программа завершится сама

	var err error
	switch os.Args[1] {
	case "serve":
		err = serve(*root, *addr)
	case "build":
		err = build(*root, *out)
	case "check":
		err = check(*root)
	default:
		err = fmt.Errorf("неизвестная команда %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}
