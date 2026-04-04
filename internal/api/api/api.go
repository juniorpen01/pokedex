package api

import (
	"encoding/json"
	"net/http"
)

// TODO: idk yet just follow the tutorial
//
//	type CoinBalanceParams struct {
//		username string
//	}
type CoinBalanceResp struct {
	Code    int `json:"code"`
	Balance int `json:"balance"`
}
type Error struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func WriteError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Error{message, code})
}

func RequestErrorHandler(w http.ResponseWriter, msg string) {
	WriteError(w, msg, http.StatusBadRequest)
}

func InternalErrorHandler(w http.ResponseWriter) {
	WriteError(w, "An unexpected error occurred", http.StatusInternalServerError)
}
