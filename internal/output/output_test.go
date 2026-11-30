package output

import (
	"bytes"
	"testing"

	"github.com/malakattallah2007/rq/internal/schema"
)

func sample() []schema.Row {
	return []schema.Row{
		{{Type: schema.String, S: "Ahmed"}, {Type: schema.Int, I: 22}},
		{{Type: schema.String, S: "Omar"}, {Type: schema.Int, I: 25}},
	}
}

func render(t *testing.T, format string, cols []string, rows []schema.Row) string {
	var buf bytes.Buffer
	w, err := New(format, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Header(cols); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if err := w.Row(r); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestFormats(t *testing.T) {
	cols := []string{"name", "age"}
	tests := []struct {
		format string
		want   string
	}{
		{"table", "name   age\nAhmed  22\nOmar   25\n"},
		{"csv", "name,age\nAhmed,22\nOmar,25\n"},
		{"json", `{"columns":["name","age"],"rows":[["Ahmed","22"],["Omar","25"]],"error":null}` + "\n"},
	}
	for _, tc := range tests {
		t.Run(tc.format, func(t *testing.T) {
			if got := render(t, tc.format, cols, sample()); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEmptyResult(t *testing.T) {
	got := render(t, "json", []string{"name"}, nil)
	want := `{"columns":["name"],"rows":[],"error":null}` + "\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCSVQuoting(t *testing.T) {
	rows := []schema.Row{{{Type: schema.String, S: `a,"b"`}}}
	got := render(t, "csv", []string{"x"}, rows)
	want := "x\n\"a,\"\"b\"\"\"\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnknownFormat(t *testing.T) {
	if _, err := New("xml", &bytes.Buffer{}); err == nil {
		t.Error("expected an error for an unknown format")
	}
}
func TestRowLengthMismatch(t *testing.T) {
	for _, f := range []string{"table", "csv", "json"} {
		w, err := New(f, &bytes.Buffer{})
		if err != nil {
			t.Fatal(err)
		}
		w.Header([]string{"a"})
		if err := w.Row(sample()[0]); err == nil {
			t.Errorf("%s: expected an error for a row with the wrong length", f)
		}
	}
}
