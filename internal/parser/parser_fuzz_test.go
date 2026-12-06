package parser

import "testing"

func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"name = 'Ahmed'",
		"age >= 20 AND active = 1",
		"(a = 'x' OR b != 'y') AND NOT c < 5",
		"broken (( syntax",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, input string) {
		_, _ = Parse(input)
	})
}
