package db

import "time"

var mockUserDetails = map[string]userDetails{
	"alex":  {loginDetails{"123ABC"}, coinDetails{100}},
	"jason": {loginDetails{"456DEF"}, coinDetails{200}},
	"marie": {loginDetails{"789GHI"}, coinDetails{300}},
}

type MockDb struct{}

func (m MockDb) GetUserLoginDetails(name string) *loginDetails {
	time.Sleep(time.Second)

	if userDetails, ok := mockUserDetails[name]; ok {
		return &userDetails.loginDetails
	}
	return nil
}
func (m MockDb) GetUserCoins(name string) *coinDetails {
	time.Sleep(time.Second)

	if userDetails, ok := mockUserDetails[name]; ok {
		return &userDetails.coinDetails
	}
	return nil
}
