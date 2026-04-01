package string_test

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDiacritics(t *testing.T) {
	cases := [...]string{"Köln Königstiger", "Grande Armée", "Luftwaffe Stalag Luft III"}
	for _, c := range cases {
		t.Log(len(c)) // byte length
		for i, v := range c {
			t.Logf("%d %d %d %c", i, c[i], v, v) // int, uint8, int32 int32 as char
		}
	}
	t.Logf("%T", ' ')
}

func TestCatStringTimes(t *testing.T) {
	data, err := os.ReadFile("text.txt")
	if err != nil {
		panic(err)
	}

	str := string(data)
	strSlice := make([]string, 0, len(str))
	for _, str := range str {
		strSlice = append(strSlice, string(str))
	}

	wg := sync.WaitGroup{}

	wg.Add(2)

	go func() {
		defer wg.Done()

		catStr := ""

		start := time.Now()

		for _, str := range strSlice {
			catStr += str
		}

		t.Log(time.Since(start))
	}()

	go func() {
		defer wg.Done()

		strBuilder := strings.Builder{}
		strBuilder.Grow(len(strSlice))

		start := time.Now()

		for _, str := range strSlice {
			strBuilder.WriteString(str)
		}

		t.Log(time.Since(start))
	}()

	wg.Wait()
}
