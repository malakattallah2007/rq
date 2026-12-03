package parser

import (
	"strings"
	"testing"
)

func TestParseProjectQuery(t *testing.T) {
	node, err := Parse("age > 20 AND city = 'Cairo'")
	if err != nil {
		t.Fatal(err)
	}
	if node == nil {
		t.Fatal("expected node")
	}
}

func TestParseParentheses(t *testing.T) {
	node, err := Parse("(age > 20 OR age < 10) AND city = 'Cairo'")
	if err != nil {
		t.Fatal(err)
	}
	if node == nil {
		t.Fatal("expected node")
	}
}

func TestParseNot(t *testing.T) {
	node, err := Parse("NOT age > 20")
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := node.(Not); !ok {
		t.Fatal("expected Not node")
	}
}

func TestPrecedence(t *testing.T) {
	node, err := Parse("a = 1 OR b = 2 AND c = 3")
	if err != nil {
		t.Fatal(err)
	}

	orNode, ok := node.(Or)
	if !ok {
		t.Fatal("expected Or node")
	}

	if _, ok := orNode.R.(And); !ok {
		t.Fatal("expected AND to have higher precedence than OR")
	}
}

func TestQuotedFlag(t *testing.T) {
	node, err := Parse("code = '007'")
	if err != nil {
		t.Fatal(err)
	}

	cmp, ok := node.(Compare)
	if !ok {
		t.Fatal("expected Compare node")
	}

	if !cmp.Quoted {
		t.Fatal("expected Quoted to be true")
	}

	if cmp.Value != "007" {
		t.Fatalf("expected value 007, got %q", cmp.Value)
	}
}

func TestUnclosedQuote(t *testing.T) {
	_, err := Parse("city = 'Cairo")
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "unclosed quote") {
		t.Fatal(err)
	}
}

func TestMissingParen(t *testing.T) {
	_, err := Parse("(age > 20")
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "expected )") {
		t.Fatal(err)
	}
}

func TestUnexpectedRightParen(t *testing.T) {
	_, err := Parse("age > 20 )")
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "unexpected token") {
		t.Fatal(err)
	}
}

func TestStringMustBeQuoted(t *testing.T) {
	_, err := Parse("city = Cairo")
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "quoted") {
		t.Fatal(err)
	}
}

func TestMissingValue(t *testing.T) {
	_, err := Parse("age >")
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "expected value") {
		t.Fatal(err)
	}
}
