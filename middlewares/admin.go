package middlewares

import (
	"net/http"
)

func AdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		role := r.Header.Get("role")

		if role != "admin" {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte("admin only"))
			return
		}

		next(w, r)
	}
}