package middleware

import (
	"log/slog"
	"net/http"

	"github.com/juniorpen01/pokedex/internal/api/api"
	"github.com/juniorpen01/pokedex/internal/api/db"
)

func Authorization(database db.UserStore) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := r.URL.Query().Get("username")
			token := r.Header.Get("authorization")
			if name == "" || token == "" {
				msg := "Invalid username or token"
				slog.Error(msg)
				api.RequestErrorHandler(w, msg)
				return
			}

			// if loginDetails := database.GetUserLoginDetails(name); loginDetails == nil {
			// 	msg := "Login details not found"
			// 	api.RequestErrorHandler(w, msg)
			// } else if loginDetails.Token != token {
			// 	msg := "Login details do not match"
			// 	slog.Error(msg)
			// 	api.RequestErrorHandler(w, msg)
			// }

			loginDetails := database.GetUserLoginDetails(name)
			if loginDetails == nil {
				msg := "Login details not found"
				api.RequestErrorHandler(w, msg)
				return
			}

			if loginDetails.Token != token {
				msg := "Login details do not match"
				slog.Error(msg)
				api.RequestErrorHandler(w, msg)
				return
			}
			// TODO

			next.ServeHTTP(w, r)

		})
	}
}
