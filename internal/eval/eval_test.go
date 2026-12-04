package eval

import (
	"strings"
	"testing"

	"github.com/malakattallah2007/rq/internal/parser"
	"github.com/malakattallah2007/rq/internal/schema"
)

var testCols = []schema.Column{
	{Name: "name"},
	{Name: "age"},
	{Name: "city"},
	{Name: "code"},
}

func ahmed() schema.Row {
	return schema.Row{
		schema.StringValue("Ahmed"),
		schema.Infer("22"),
		schema.StringValue("Cairo"),
		schema.StringValue("007"),
	}
}

func sara() schema.Row {
	return schema.Row{
		schema.StringValue("Sara"),
		schema.Infer("19"),
		schema.StringValue("Alex"),
		schema.StringValue("008"),
	}
}

func match(t *testing.T, query string, row schema.Row) (bool, error) {
	t.Helper()
	node, err := parser.Parse(query)
	if err != nil {
		t.Fatalf("parse %q: %v", query, err)
	}
	return Match(node, testCols, row)
}

func TestProjectQuery(t *testing.T) {
	q := "age > 20 AND city = 'Cairo'"
	got, err := match(t, q, ahmed())
	if err != nil || !got {
		t.Fatalf("Ahmed: got %v, %v; want true", got, err)
	}
	got, err = match(t, q, sara())
	if err != nil || got {
		t.Fatalf("Sara: got %v, %v; want false", got, err)
	}
}

func TestOr(t *testing.T) {
	got, err := match(t, "age < 20 OR city = 'Cairo'", sara())
	if err != nil || !got {
		t.Fatalf("got %v, %v; want true", got, err)
	}
}

func TestNot(t *testing.T) {
	got, err := match(t, "NOT city = 'Cairo'", ahmed())
	if err != nil || got {
		t.Fatalf("got %v, %v; want false", got, err)
	}
	got, err = match(t, "NOT city = 'Cairo'", sara())
	if err != nil || !got {
		t.Fatalf("got %v, %v; want true", got, err)
	}
}

func TestParentheses(t *testing.T) {
	q := "(age < 20 OR age > 28) AND city != 'Cairo'"
	got, err := match(t, q, sara())
	if err != nil || !got {
		t.Fatalf("Sara: got %v, %v; want true", got, err)
	}
	got, err = match(t, q, ahmed())
	if err != nil || got {
		t.Fatalf("Ahmed: got %v, %v; want false", got, err)
	}
}

func TestQuotedStaysString(t *testing.T) {
	got, err := match(t, "code = '007'", ahmed())
	if err != nil || !got {
		t.Fatalf("code = '007': got %v, %v; want true", got, err)
	}
	got, err = match(t, "code = '7'", ahmed())
	if err != nil || got {
		t.Fatalf("code = '7': got %v, %v; want false", got, err)
	}
}

func TestTypeMismatch(t *testing.T) {
	if _, err := match(t, "age > 'abc'", ahmed()); err == nil {
		t.Fatal("expected type mismatch error")
	}
	if _, err := match(t, "city > 5", ahmed()); err == nil {
		t.Fatal("expected type mismatch error")
	}
}

func TestErrorNamesColumn(t *testing.T) {
	_, err := match(t, "age > 'abc'", ahmed())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), `column "age"`) {
		t.Fatalf("error should name the column, got: %v", err)
	}
}

func TestColumnNotFound(t *testing.T) {
	_, err := match(t, "salary > 5", ahmed())
	if err == nil {
		t.Fatal("expected column not found error")
	}
	if !strings.Contains(err.Error(), "salary") {
		t.Fatalf("error should name the column, got: %v", err)
	}
}

func TestProject(t *testing.T) {
	got := Project([]string{"city", "name"}, testCols, ahmed())
	if len(got) != 2 {
		t.Fatalf("expected 2 values, got %d", len(got))
	}
	if got[0].S != "Cairo" || got[1].S != "Ahmed" {
		t.Fatalf("wrong order or values: %v", got)
	}
}