// Package shortenerhttp — практическая задача: REST-сервис сокращения ссылок
// на стандартном net/http (маршруты с методами и параметрами — Go 1.22+).
//
//	POST /api/links  {"url": "https://..."}  → 201 {"code": "1", "short": "http://host/1"}
//	GET  /{code}                             → 302 Location: <исходный URL>
//	GET  /healthz                            → 200 ok
package shortenerhttp

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/esenin9426/go-programming/problems/libraries/tinyurl"
)

type Server struct {
	codec tinyurl.Codec
	log   *slog.Logger
}

func New(log *slog.Logger) *Server {
	return &Server{codec: tinyurl.Constructor(), log: log}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/links", s.createLink)
	mux.HandleFunc("GET /{code}", s.redirect)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	return s.logging(mux)
}

type createReq struct {
	URL string `json:"url"`
}

type createResp struct {
	Code  string `json:"code"`
	Short string `json:"short"`
}

func (s *Server) createLink(w http.ResponseWriter, r *http.Request) {
	var req createReq
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	u, err := url.Parse(req.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		writeError(w, http.StatusUnprocessableEntity, "url must be absolute http(s) URL")
		return
	}
	code := s.codec.Shorten(req.URL)
	writeJSON(w, http.StatusCreated, createResp{Code: code, Short: "http://" + r.Host + "/" + code})
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	long, ok := s.codec.Lookup(r.PathValue("code"))
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	http.Redirect(w, r, long, http.StatusFound)
}

// statusRecorder запоминает код ответа для логирования.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logging — middleware: функция, оборачивающая http.Handler.
func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.log.Info("http", "method", r.Method, "path", r.URL.Path, "status", rec.status, "dur", time.Since(start))
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
