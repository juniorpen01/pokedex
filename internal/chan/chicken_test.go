package chan_test

import (
	"math/rand"
	"testing"
	"time"
)

// func TestChicken(t *testing.T) {
// 	sites := [...]string{"walmart.com", "costco.com", "wholefood.com"}
// 	chickenChan := make(chan string)

// 	for _, site := range sites {
// 		go checkChickenPrices(site, chickenChan)
// 	}
// 	sendMessage(chickenChan)
// }

// func checkChickenPrices(site string, c chan<- string) {
// 	highestPrice: // wait this gon be so stupid
// 	for {
// 		time.Sleep(time.Second * 1)
// 		price := rand.Float32()
// 	}
// }

// func sendMessage(c <-chan string) {

// }

func TestSearch(t *testing.T) {
	cities := [...]string{"Berlin", "Moscow", "Paris", "Prague", "Tokyo", "London", "Washington, D.C.", "Warsaw", "Rome"}

	cityChan := make(chan string)

	panzers := [...]string{"Panzer IV", "Panther", "Tiger I", "Königstiger"}

	panzerChan := make(chan string)

	for _, city := range cities {
		go checkCityCosts(city, cityChan)
	}

	for _, panzer := range panzers {
		go checkPanzerCosts(panzer, panzerChan)
	}

	sendMessage(cityChan, panzerChan, t)
}

func checkPanzerCosts(panzer string, c chan<- string) {
	highestPossiblePrice := float32(300_000)
	maxPrice := float32(50_000)
	for {
		time.Sleep(time.Second * 1)
		price := rand.Float32() * highestPossiblePrice
		if price <= maxPrice {
			c <- panzer
			break
		}
	}
}

func checkCityCosts(site string, c chan<- string) {
	highestPossiblePrice := float32(20_000_000_000_000)
	maxPrice := float32(2_000_000_000_000)
	for {
		time.Sleep(time.Second * 1)
		price := rand.Float32() * highestPossiblePrice
		if price <= maxPrice {
			c <- site
			break
		}
	}
}

func sendMessage(cityChan, panzerChan <-chan string, t *testing.T) {
	select {
	case city := <-cityChan:
		t.Logf("Found a deal on cities at %s", city)
	case panzer := <-panzerChan:
		t.Logf("Found a deal on panzers with %s", panzer)
	}
}
