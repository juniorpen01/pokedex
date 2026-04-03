package middleware

import (
	"log/slog"
	"net/http"

	"github.com/juniorpen01/pokedex/internal/api/api"
)

func Authorization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("username")
		token := r.Header.Get("authorization")
		if name == "" || token == "" {
			msg := "Invalid username or token"
			slog.Error(msg)
			api.RequestErrorHandler(w, msg)
		} else {
			next.ServeHTTP(w, r)
		}

		// panic("Not implemented")
	})
}
