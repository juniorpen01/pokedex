package goroutine_test

import (
	"math/rand"
	"sync"
	"testing"
	"time"
)

func TestSync(t *testing.T) {
	data := []string{"id1", "id2", "id3", "id4", "id5", "id6"}
	data = append(data, "id7", "id8", "id9", "id10", "id11", "id12")

	start := time.Now()

	results := make([]string, 0, len(data))

	wg := sync.WaitGroup{}

	m := sync.RWMutex{}

	// process data
	for _, d := range data {
		wg.Go(func() {
			delay := rand.Float32() * 2000

			time.Sleep(time.Duration(delay) * time.Millisecond)

			t.Log(delay, d)
			m.Lock()
			results = append(results, d)
			m.Unlock()
			m.RLock()
			t.Log(results)
			m.RUnlock()
		})
	}

	wg.Wait()

	t.Log(results, time.Since(start))
}
