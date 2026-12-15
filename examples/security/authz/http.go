package authz

import (
	"errors"
	"net/http"
)

// Require — middleware маршрута: без права — 401 или 403.
//
//	mux.Handle("POST /v1/kb/{id}/documents", authz.Default.Require(authz.KBWrite, upload))
func (pol Policy) Require(perm Permission, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := pol.Check(r.Context(), perm); err != nil {
			code := http.StatusForbidden
			if errors.Is(err, ErrUnauthenticated) {
				code = http.StatusUnauthorized
			}
			http.Error(w, http.StatusText(code), code)
			return
		}
		next.ServeHTTP(w, r)
	})
}
