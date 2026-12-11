---
title: HTTP-сервер и клиент
description: net/http — обработчики, маршрутизация с методами и параметрами, middleware, таймауты, HTTP-клиент.
---

## Минимальный сервер

```go
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Привет, %s!\n", r.PathValue("name"))
	})
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

С Go 1.22 стандартный `ServeMux` понимает **методы** (`GET /path`), **параметры** (`{id}`), «хвост» (`{path...}`) и точное совпадение (`/{$}`). Для большинства сервисов внешний роутер больше не нужен.

Каждый запрос обрабатывается в **своей горутине**, поэтому общее состояние обработчиков нужно защищать.

## Handler и HandlerFunc

```go
type Handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}
// HandlerFunc — адаптер: обычная функция становится Handler
type HandlerFunc func(http.ResponseWriter, *http.Request)
```

Обработчики удобно делать методами структуры, которая держит зависимости:

```go
type API struct {
	repo *repo.Repo
	log  *slog.Logger
}

func (a *API) getNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	note, err := a.repo.Get(r.Context(), id) // контекст запроса — отменится, если клиент ушёл
	switch {
	case errors.Is(err, repo.ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case err != nil:
		a.log.Error("get note", "id", id, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(note)
	}
}
```

## Middleware

Middleware — функция `func(http.Handler) http.Handler`: логирование, аутентификация, метрики, восстановление после паники, CORS.

```go
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = rand.Text() // crypto/rand, Go 1.24+
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(WithRequestID(r.Context(), id)))
	})
}

handler := RequestID(Logging(mux))
```

Полный пример с логированием статуса — в [практикуме](/libraries/practice/#rest-сервис-сокращения-ссылок).

## Таймауты сервера

`http.ListenAndServe` по умолчанию **без таймаутов** — медленный клиент может держать соединение бесконечно. В продакшене:

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           handler,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       30 * time.Second,
	WriteTimeout:      30 * time.Second, // для стриминга LLM-ответов увеличьте или задайте через ResponseController
	IdleTimeout:       120 * time.Second,
}
```

Корректную остановку сервера (`srv.Shutdown`) разбираем в модуле про Kubernetes.

## HTTP-клиент

```go
var client = &http.Client{Timeout: 10 * time.Second} // один на приложение: он держит пул соединений

func getJSON[T any](ctx context.Context, url string) (T, error) {
	var out T
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return out, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close() // всегда, иначе соединение не вернётся в пул
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return out, fmt.Errorf("GET %s: %s: %s", url, resp.Status, body)
	}
	return out, json.NewDecoder(resp.Body).Decode(&out)
}
```

Ошибки новичков: `http.Get` без таймаута (висит вечно), незакрытое `Body`, новый `http.Client` на каждый запрос.

## Проверяем API из VS Code: REST Client

Вместо Postman и длинных команд `curl` запросы удобно хранить рядом с кодом в `.http`-файлах. Это позволяет расширение **REST Client** (`humao.rest-client`). Над каждым запросом появляется **Send Request**, а ответ открывается в соседней вкладке. Переменные, ответы предыдущих запросов и переменные окружения подставляются через `{{...}}`.

@include examples/shortener/api.http http

Запустите сервис (`F5` → **Сокращатель ссылок**) и пройдитесь по запросам. Файлы `.http` коммитятся в git, и это заодно живая документация API.

## Server-Sent Events (стриминг)

Пригодится для стриминга ответа LLM в браузер:

```go
func stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)
	for i := range 5 {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(300 * time.Millisecond):
		}
		fmt.Fprintf(w, "data: токен %d\n\n", i)
		rc.Flush() // отправить клиенту сейчас, не дожидаясь конца ответа
	}
}
```

## Когда нужен chi

[`go-chi/chi`](https://github.com/go-chi/chi) совместим с `net/http` и добавляет группы маршрутов, подроутеры и набор middleware:

```go
r := chi.NewRouter()
r.Use(middleware.RequestID, middleware.Recoverer, middleware.Timeout(30*time.Second))
r.Route("/api/notes", func(r chi.Router) {
	r.Use(auth)
	r.Get("/", list)
	r.Post("/", create)
	r.Get("/{id}", get)
})
```

## Проверьте себя

```quiz
? Что не так с `http.Get(url)` в продакшен-коде?
- он не поддерживает HTTPS
+ у клиента по умолчанию нет таймаута, и запрос может висеть бесконечно
- он не возвращает ошибку
- он медленнее `curl`
> Создавайте свой `http.Client{Timeout: ...}` или передавайте контекст с таймаутом.

? Что обязательно сделать с `resp.Body`?
+ закрыть: `defer resp.Body.Close()`
- ничего, он закрывается сборщиком мусора
- прочитать через `ioutil`
- закрыть только при ошибке
> Иначе соединение не вернётся в пул.

? Как с Go 1.22 зарегистрировать обработчик `GET /items/{id}` и получить `id`?
- нужен gorilla/mux или chi
+ `mux.HandleFunc("GET /items/{id}", h)` и `r.PathValue("id")`
- `mux.Get("/items/:id", h)` и `r.Param("id")`
- `http.Route("GET", "/items/{id}")`

? Какие таймауты стоит задать у `http.Server`?
+ `ReadHeaderTimeout`
+ `ReadTimeout` и `WriteTimeout` или `IdleTimeout`
- `DialTimeout`
- никакие, значения по умолчанию безопасны
> Без `ReadHeaderTimeout` медленный клиент держит соединение сколько угодно (атака Slowloris).
```
