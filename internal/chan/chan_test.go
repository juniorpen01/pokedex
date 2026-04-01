package chan_test

import (
	"sync"
	"testing"
	"time"
)

func TestChans(t *testing.T) {
	c := make(chan int, 4)

	wg := sync.WaitGroup{}

	wg.Go(func() {
		t.Log("Waiting for response...")
		for e := range c {
			t.Logf("Got response: %d", e) // WARN
		}
	})

	wg.Go(func() {
		t.Log("THE COOLER Waiting for response...")
		for e := range c {
			t.Logf("THE COOLER Got response: %d", e) // WARN
		}
	})

	wg.Go(func() {
		defer close(c)
		t.Log("Processing...")
		time.Sleep(time.Second)
		for i := range 32 {
			c <- i
		}
	})

	wg.Wait()
}
