package string_test

import "testing"

func TestDiacritics(t *testing.T) {
	cases := []string{"Köln Königstiger", "Grande Armée"}
	for _, c := range cases {
		for i, v := range c {
			t.Logf("%d %c", i, v)
		}
	}
}
