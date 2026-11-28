
package reader

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/malakattallah2007/rq/internal/schema"
)

func createTestCSV(t *testing.T, content string) string {
	t.Helper()

	file, err := os.CreateTemp("", "test-*.csv")
	if err != nil {
		t.Fatal(err)
	}

	_, err = file.WriteString(content)
	if err != nil {
		file.Close()
		t.Fatal(err)
	}

	file.Close()

	t.Cleanup(func() {
		os.Remove(file.Name())
	})

	return file.Name()
}

func TestValidCSV(t *testing.T) {
	path := createTestCSV(t,
		"Name,Age,City\nAhmed,20,Cairo\nSara,22,Alex\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if len(c.Schema()) != 3 {
		t.Fatalf("expected 3 columns, got %d", len(c.Schema()))
	}

	if c.Schema()[0].Name != "Name" {
		t.Errorf("unexpected column name: %s", c.Schema()[0].Name)
	}

	row, err := c.Next()
	if err != nil {
		t.Fatal(err)
	}

	if row[0].S != "Ahmed" || row[1].I != 20 {
		t.Errorf("unexpected row: %+v", row)
	}

	_, err = c.Next()
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestQuotedFields(t *testing.T) {
	path := createTestCSV(t,
		"Name,Age,City\n"+
			`"Mai ""Mimi"" Hassan",23,Cairo`+"\n"+
			`Mona,21,"New Cairo, Egypt"`+"\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	row, err := c.Next()
	if err != nil {
		t.Fatal(err)
	}

	if row[0].S != `Mai "Mimi" Hassan` {
		t.Errorf("unexpected name: %s", row[0].S)
	}

	row, err = c.Next()
	if err != nil {
		t.Fatal(err)
	}

	if row[2].S != "New Cairo, Egypt" {
		t.Errorf("unexpected city: %s", row[2].S)
	}
}

func TestEmptyLines(t *testing.T) {
	path := createTestCSV(t,
		"Name,Age\nAhmed,20\n\nSara,22\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	for i := 0; i < 2; i++ {
		_, err := c.Next()
		if err != nil {
			t.Fatal(err)
		}
	}

	_, err = c.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestWrongColumnCount(t *testing.T) {
	tests := []struct {
		name string
		row  string
	}{
		{"MissingColumn", "Ali,25\n"},
		{"ExtraColumn", "Ali,25,Cairo,Extra\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestCSV(t,
				"Name,Age,City\n"+tt.row)

			c, err := NewCSV(path)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			_, err = c.Next()
			if err == nil {
				t.Fatal("expected column count error")
			}

			if !strings.Contains(err.Error(), "line 2") {
				t.Errorf("expected line 2, got: %v", err)
			}
		})
	}
}

func TestLineEndings(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"Unix", "Name,Age\nAhmed,20\n"},
		{"Windows", "Name,Age\r\nAhmed,20\r\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestCSV(t, tt.content)

			c, err := NewCSV(path)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			row, err := c.Next()
			if err != nil {
				t.Fatal(err)
			}

			if row[0].S != "Ahmed" {
				t.Errorf("unexpected name: %s", row[0].S)
			}
		})
	}
}

func TestMalformedQuotes(t *testing.T) {
	path := createTestCSV(t,
		"Name,Age\n\"Ahmed,20\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.Next()

	if err == nil {
		t.Fatal("expected malformed CSV error")
	}

	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("expected line 2, got: %v", err)
	}
}

func TestEmptyFile(t *testing.T) {
	path := createTestCSV(t, "")

	_, err := NewCSV(path)
	if err == nil {
		t.Fatal("expected empty file error")
	}
}

func TestHeaderOnly(t *testing.T) {
	path := createTestCSV(t, "Name,Age\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if len(c.Schema()) != 2 {
		t.Fatal("expected 2 columns")
	}

	_, err = c.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestBOM(t *testing.T) {
	path := createTestCSV(t,
		"\uFEFFName,Age\nAhmed,20\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if c.Schema()[0].Name != "Name" {
		t.Errorf("BOM was not removed: %q", c.Schema()[0].Name)
	}
}

func TestMultilineQuotedField(t *testing.T) {
	path := createTestCSV(t,
		"Name,Description\n"+
			`Ahmed,"First line`+"\n"+
			`Second line"`+"\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	row, err := c.Next()
	if err != nil {
		t.Fatal(err)
	}

	expected := "First line\nSecond line"
	if row[1].S != expected {
		t.Errorf("expected %q, got %q", expected, row[1].S)
	}
}

func TestMissingFile(t *testing.T) {
	_, err := NewCSV("this_file_does_not_exist.csv")
	if err == nil {
		t.Fatal("expected file not found error")
	}
}

func TestSchemaTypes(t *testing.T) {
	path := createTestCSV(t,
		"Name,Age,Score\nAhmed,20,95.5\n")

	c, err := NewCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	row, err := c.Next()
	if err != nil {
		t.Fatal(err)
	}

	if row[0].Type != schema.String {
		t.Error("Name should be String")
	}

	if row[1].Type != schema.Int {
		t.Error("Age should be Int")
	}

	if row[2].Type != schema.Float {
		t.Error("Score should be Float")
	}
}
