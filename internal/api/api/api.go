package api

// TODO: idk yet just follow the tutorial
type CoinBalanceParams struct {
	username string
}
type CoinBalanceResp struct {
	code, balance int
}
type Error struct {
	code    int
	message string
}
