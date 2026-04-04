package server

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/juniorpen01/pokedex/internal/api/db"
	"github.com/juniorpen01/pokedex/internal/api/handlers"
	"github.com/juniorpen01/pokedex/internal/api/middleware"
)

const port = 8080

func CreateAndRun() {
	db := db.MockDb{}

	http.Handle("/account", middleware.Authorization(db)(http.HandlerFunc(handlers.GetCoinBalance(db))))

	addr := fmt.Sprintf(":%d", port)
	url := fmt.Sprintf("http://localhost:%d", port)

	slog.Info("Server running", "url", url)
	if err := http.ListenAndServe(addr, nil); err != nil {
		slog.Error(err.Error())
	}
}
