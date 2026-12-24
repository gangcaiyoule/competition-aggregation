package middleware

import (
	"net/http"
	"strings"

	"competition-aggregation/api/internal/httputil"
)

func InternalToken(expected string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if expected == "" || token == "" || token != expected {
				httputil.Error(w, http.StatusUnauthorized, "unauthorized", "invalid internal token", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) })
}
