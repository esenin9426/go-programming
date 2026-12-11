// Свой сайт на стандартной библиотеке: гостевая книга с шаблонами, статикой,
// формой и защитой от CSRF. Шаблоны и CSS вшиты в бинарник через embed.
//
//	go run ./examples/network/site
//	open http://localhost:8090
package main

import (
	"context"
	"embed"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static
var staticFS embed.FS

type entry struct {
	Name, Text string
	At         time.Time
}

type site struct {
	tmpl *template.Template

	mu      sync.RWMutex
	entries []entry
}

func main() {
	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"date": func(t time.Time) string { return t.Format("02.01.2006 15:04") },
	}).ParseFS(templatesFS, "templates/*.html"))
	s := &site{tmpl: tmpl}

	static, _ := fs.Sub(staticFS, "static")
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheFor(24*time.Hour, http.FileServerFS(static))))
	mux.HandleFunc("GET /{$}", s.index) // {$} — только сам корень, а не «всё остальное»
	mux.HandleFunc("POST /entries", s.create)
	mux.HandleFunc("GET /about", s.about)

	// CrossOriginProtection (Go 1.25) отклоняет POST с чужих сайтов по заголовкам
	// Sec-Fetch-Site и Origin — защита от CSRF без токенов в формах.
	handler := securityHeaders(http.NewCrossOriginProtection().Handler(mux))

	srv := &http.Server{
		Addr:              ":8090",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()
	slog.Info("сайт запущен", "url", "http://localhost:8090")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

// render выполняет шаблон в буфер: если шаблон упадёт на середине,
// пользователь получит 500, а не половину страницы.
func (s *site) render(w http.ResponseWriter, status int, name string, data any) {
	var buf strings.Builder
	if err := s.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		slog.Error("template", "name", name, "err", err)
		http.Error(w, "внутренняя ошибка", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write([]byte(buf.String()))
}

type indexData struct {
	Title   string
	Entries []entry
	Flash   string
	Form    entry
	Errors  map[string]string
}

func (s *site) index(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "index.html", indexData{
		Title: "Гостевая книга", Entries: s.list(), Flash: popFlash(w, r),
	})
}

func (s *site) about(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "about.html", map[string]string{"Title": "О сайте"})
}

func (s *site) create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10) // не даём прислать гигабайт
	if err := r.ParseForm(); err != nil {
		http.Error(w, "плохая форма", http.StatusBadRequest)
		return
	}
	e := entry{
		Name: strings.TrimSpace(r.PostFormValue("name")),
		Text: strings.TrimSpace(r.PostFormValue("text")),
		At:   time.Now(),
	}
	errs := map[string]string{}
	if e.Name == "" || utf8.RuneCountInString(e.Name) > 40 {
		errs["name"] = "Имя от 1 до 40 символов"
	}
	if e.Text == "" || utf8.RuneCountInString(e.Text) > 500 {
		errs["text"] = "Сообщение от 1 до 500 символов"
	}
	if len(errs) > 0 {
		// Ошибка — показываем форму снова с введёнными данными и статусом 422.
		s.render(w, http.StatusUnprocessableEntity, "index.html", indexData{
			Title: "Гостевая книга", Entries: s.list(), Form: e, Errors: errs,
		})
		return
	}
	s.mu.Lock()
	s.entries = append(s.entries, e)
	s.mu.Unlock()

	setFlash(w, "Спасибо, запись добавлена!")
	// Post/Redirect/Get: после POST — редирект, чтобы F5 не отправил форму повторно.
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *site) list() []entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entry, len(s.entries))
	for i, e := range s.entries { // новые сверху
		out[len(s.entries)-1-i] = e
	}
	return out
}

// Flash-сообщение живёт в cookie ровно до следующего показа страницы.
func setFlash(w http.ResponseWriter, msg string) {
	//nolint:gosec // без Secure: пример работает на http://localhost; за HTTPS добавьте Secure: true
	http.SetCookie(w, &http.Cookie{
		Name: "flash", Value: url.QueryEscape(msg), Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 60,
	})
}

func popFlash(w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie("flash")
	if err != nil {
		return ""
	}
	http.SetCookie(w, &http.Cookie{Name: "flash", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode}) //nolint:gosec // см. setFlash
	msg, _ := url.QueryUnescape(c.Value)                                                                                  // значения cookie ограничены ASCII — поэтому экранируем
	return msg
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func cacheFor(d time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(int(d.Seconds())))
		next.ServeHTTP(w, r)
	})
}
