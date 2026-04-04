package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/juniorpen01/pokedex/internal/api/api"
	"github.com/juniorpen01/pokedex/internal/api/db"
)

// TODO: understand how to override strip slashes

// NOTE: i think i just found out that one should use contexts instead of create these higher order fns or smth like that
func GetCoinBalance(database db.UserStore) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		// WARN: a bit of copypaste and wetness; couldve marshaled; nvm it seemingly weird and hacky so shut up
		name := r.URL.Query().Get("username")
		if name == "" {
			msg := "Invalid username"
			slog.Error(msg)
			api.RequestErrorHandler(w, msg)
			return
		}

		coinDetails := database.GetUserCoins(name)
		if coinDetails == nil {
			msg := "Coin details not found"
			slog.Error(msg)
			api.RequestErrorHandler(w, msg)
			return
		}

		w.Header().Set("content-type", "application/json")

		resp := api.CoinBalanceResp{Code: http.StatusOK, Balance: coinDetails.Coins}
		json.NewEncoder(w).Encode(resp)
	}
}
