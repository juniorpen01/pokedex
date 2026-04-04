package db

type UserStore interface {
	GetUserLoginDetails(name string) *loginDetails
	GetUserCoins(name string) *coinDetails
}

type userDetails struct {
	// id   int
	loginDetails
	coinDetails
}

type loginDetails struct {
	Token string
	// userid int
}

type coinDetails struct {
	Coins int
	//, userid int
}
