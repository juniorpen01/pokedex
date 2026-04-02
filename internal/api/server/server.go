package server

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/juniorpen01/pokedex/internal/api/middleware"
)

const port = 8080

func CreateAndRun() {
	// http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("dougdougsougsoug"))
	// })

	// http.HandleFunc("GET /bases", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("dougdougsougsougbases"))
	// })

	// http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("dougdougsougsoug/"))
	// })

	http.Handle("/account", middleware.Authorization(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))

	addr := fmt.Sprintf(":%d", port)
	url := fmt.Sprintf("http://localhost:%d", port)

	slog.Info("Server running", "url", url)
	if err := http.ListenAndServe(addr, nil); err != nil {
		slog.Error(err.Error())
	}
}
