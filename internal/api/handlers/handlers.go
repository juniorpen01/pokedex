package handlers

import "net/http"

// TODO: understand how to override strip slashes

func GetCoinBalance(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("dougdougsougsoug/"))
}
