// Package httpapi — транспортный слой: разбирает HTTP-запросы, вызывает
// сервис и превращает ошибки предметной области в коды ответа.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/esenin9426/go-programming/examples/patterns/notes/internal/note"
)

// NoteService — методы сервиса, которые нужны обработчикам. Снова интерфейс
// у потребителя: в тестах HTTP-слоя сервис можно подменить.
type NoteService interface {
	Create(ctx context.Context, owner, title, body string) (note.Note, error)
	Get(ctx context.Context, owner string, id int64) (note.Note, error)
	List(ctx context.Context, owner string) ([]note.Note, error)
	Delete(ctx context.Context, owner string, id int64) error
}

type Handler struct {
	svc NoteService
	log *slog.Logger
}

func New(svc NoteService, log *slog.Logger) http.Handler {
	h := &Handler{svc: svc, log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", h.list)
	mux.HandleFunc("POST /notes", h.create)
	mux.HandleFunc("GET /notes/{id}", h.get)
	mux.HandleFunc("DELETE /notes/{id}", h.delete)
	return requireUser(mux)
}

type ctxKey struct{}

// requireUser — упрощённая аутентификация для примера: пользователь в
// заголовке X-User. Как сделать по-настоящему — в модуле «Безопасность».
func requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := r.Header.Get("X-User")
		if u == "" {
			writeErr(w, http.StatusUnauthorized, "нужен заголовок X-User")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

func user(r *http.Request) string { return r.Context().Value(ctxKey{}).(string) }

type noteDTO struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// toDTO отделяет формат API от модели: поле Owner наружу не попадает,
// а модель можно менять, не ломая клиентов.
func toDTO(n note.Note) noteDTO { return noteDTO{n.ID, n.Title, n.Body} }

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct{ Title, Body string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	n, err := h.svc.Create(r.Context(), user(r), in.Title, in.Body)
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toDTO(n))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id должен быть числом")
		return
	}
	n, err := h.svc.Get(r.Context(), user(r), id)
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDTO(n))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ns, err := h.svc.List(r.Context(), user(r))
	if err != nil {
		h.fail(w, err)
		return
	}
	out := make([]noteDTO, 0, len(ns)) // пустой список — [], а не null
	for _, n := range ns {
		out = append(out, toDTO(n))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id должен быть числом")
		return
	}
	if err := h.svc.Delete(r.Context(), user(r), id); err != nil {
		h.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// fail — единственное место, где ошибки предметной области становятся
// HTTP-кодами. Неизвестная ошибка — 500, а подробности только в лог.
func (h *Handler) fail(w http.ResponseWriter, err error) {
	var ve *note.ValidationError
	switch {
	case errors.As(err, &ve):
		writeErr(w, http.StatusUnprocessableEntity, ve.Error())
	case errors.Is(err, note.ErrNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, note.ErrForbidden):
		writeErr(w, http.StatusForbidden, err.Error())
	default:
		h.log.Error("внутренняя ошибка", "err", err)
		writeErr(w, http.StatusInternalServerError, "внутренняя ошибка")
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
