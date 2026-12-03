package parser

import "testing"

func TestParse(t *testing.T) {
	node, err := Parse("age >= 20 AND city = 'Cairo'")

	if err != nil {
		t.Fatal(err)
	}

	if node == nil {
		t.Fatal("expected node")
	}
}
