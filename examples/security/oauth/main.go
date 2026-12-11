// Вход через GitHub (OAuth 2.0 Authorization Code + PKCE) и серверные сессии.
//
//  1. Зарегистрируйте OAuth App: GitHub → Settings → Developer settings →
//     OAuth Apps → New. Homepage: http://localhost:8094,
//     callback: http://localhost:8094/callback.
//
//  2. Запустите:
//
//     GITHUB_CLIENT_ID=... GITHUB_CLIENT_SECRET=... go run ./examples/security/oauth
//
// Секрет берётся только из окружения и никогда не попадает в код и логи.
package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

type user struct {
	Login string `json:"login"`
	Name  string `json:"name"`
}

type session struct {
	user    user
	expires time.Time
}

// sessions — серверное хранилище: в cookie лежит только случайный ID.
// В продакшене — Redis или таблица в Postgres, чтобы сессии пережили
// перезапуск и работали на нескольких репликах.
type sessions struct {
	mu sync.Mutex
	m  map[string]session
}

func (s *sessions) create(u user) string {
	id := rand.Text() // 128 бит случайности, base32
	s.mu.Lock()
	s.m[id] = session{u, time.Now().Add(24 * time.Hour)}
	s.mu.Unlock()
	return id
}

func (s *sessions) get(id string) (user, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ss, ok := s.m[id]
	if !ok || time.Now().After(ss.expires) {
		delete(s.m, id)
		return user{}, false
	}
	return ss.user, true
}

func (s *sessions) delete(id string) {
	s.mu.Lock()
	delete(s.m, id)
	s.mu.Unlock()
}

func setCookie(w http.ResponseWriter, name, value string, maxAge time.Duration) {
	//nolint:gosec // Secure: false только для демо на http://localhost; на HTTPS — true
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/",
		MaxAge:   int(maxAge.Seconds()),
		HttpOnly: true,                 // недоступна из JavaScript — XSS не украдёт сессию
		Secure:   false,                // на HTTPS обязательно true; здесь localhost по HTTP
		SameSite: http.SameSiteLaxMode, // не отправляется с чужих сайтов в POST-запросах
	})
}

var page = template.Must(template.New("").Parse(`<!doctype html><meta charset="utf-8">
<title>OAuth-демо</title>
{{if .}}<p>Вы вошли как <b>{{.Login}}</b> {{with .Name}}({{.}}){{end}}</p>
<form method="post" action="/logout"><button>Выйти</button></form>
{{else}}<p><a href="/login">Войти через GitHub</a></p>{{end}}`))

func main() {
	id, secret := os.Getenv("GITHUB_CLIENT_ID"), os.Getenv("GITHUB_CLIENT_SECRET")
	if id == "" || secret == "" {
		fmt.Fprintln(os.Stderr, "задайте GITHUB_CLIENT_ID и GITHUB_CLIENT_SECRET (см. комментарий в начале файла)")
		os.Exit(2)
	}
	conf := &oauth2.Config{
		ClientID: id, ClientSecret: secret,
		Endpoint:    github.Endpoint,
		RedirectURL: "http://localhost:8094/callback",
		Scopes:      []string{"read:user"}, // минимально необходимые права
	}
	store := &sessions{m: map[string]session{}}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var u *user
		if c, err := r.Cookie("session"); err == nil {
			if uu, ok := store.get(c.Value); ok {
				u = &uu
			}
		}
		page.Execute(w, u)
	})

	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		state := rand.Text()                  // защита от CSRF на шаге callback
		verifier := oauth2.GenerateVerifier() // PKCE: код бесполезен без verifier
		setCookie(w, "oauth_state", state, 10*time.Minute)
		setCookie(w, "oauth_verifier", verifier, 10*time.Minute)
		http.Redirect(w, r, conf.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), http.StatusFound)
	})

	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		st, err1 := r.Cookie("oauth_state")
		ver, err2 := r.Cookie("oauth_verifier")
		got := r.URL.Query().Get("state")
		if err1 != nil || err2 != nil || subtle.ConstantTimeCompare([]byte(st.Value), []byte(got)) != 1 {
			http.Error(w, "некорректный state: начните вход заново", http.StatusBadRequest)
			return
		}
		setCookie(w, "oauth_state", "", -1)
		setCookie(w, "oauth_verifier", "", -1)

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		tok, err := conf.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(ver.Value))
		if err != nil {
			log.Warn("обмен кода не удался", "err", err) // токены и секреты в лог не пишем
			http.Error(w, "вход не удался", http.StatusBadGateway)
			return
		}
		u, err := fetchUser(ctx, conf.Client(ctx, tok))
		if err != nil {
			log.Warn("профиль GitHub", "err", err)
			http.Error(w, "вход не удался", http.StatusBadGateway)
			return
		}
		// Новый ID сессии после входа — защита от фиксации сессии.
		setCookie(w, "session", store.create(u), 24*time.Hour)
		log.Info("вход", "login", u.Login)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("session"); err == nil {
			store.delete(c.Value)
		}
		setCookie(w, "session", "", -1)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	srv := &http.Server{
		Addr:              "localhost:8094",
		Handler:           http.NewCrossOriginProtection().Handler(mux), // CSRF для POST /logout
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Info("откройте http://localhost:8094")
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Error("сервер", "err", err)
		os.Exit(1)
	}
}

func fetchUser(ctx context.Context, c *http.Client) (user, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	resp, err := c.Do(req)
	if err != nil {
		return user{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return user{}, fmt.Errorf("GitHub API: %s", resp.Status)
	}
	var u user
	return u, json.NewDecoder(resp.Body).Decode(&u)
}
