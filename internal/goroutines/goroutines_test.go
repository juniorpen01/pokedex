package goroutines_test

import (
	"math/rand"
	"testing"
	"time"
)

func TestSync(t *testing.T) {
	data := []string{"id1", "id2", "id3", "id4", "id5", "id6"}

	start := time.Now()

	// process data
	for _, d := range data {
		delay := rand.Float32() * 2000
		time.Sleep(time.Duration(delay) * time.Millisecond)
		t.Log(delay, d)
	}

	t.Log(time.Since(start))
}
