
package main

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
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

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		os.Remove(file.Name())
	})

	return file.Name()
}

func TestValidCSV(t *testing.T) {
	filename := createTestCSV(t,
		"Name,Age,City\nAhmed,20,Cairo\nSara,22,Alex\n")

	c, err := OpenCSV(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if len(c.Header()) != 3 {
		t.Fatalf("expected 3 columns in header, got %d", len(c.Header()))
	}

	for i := 0; i < 2; i++ {
		row, err := c.Next()
		if err != nil {
			t.Fatal(err)
		}

		if len(row) != 3 {
			t.Fatalf("expected 3 columns, got %d", len(row))
		}
	}

	_, err = c.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestQuotedFields(t *testing.T) {
	filename := createTestCSV(t,
		"Name,Age,City\n"+
			`"Mai ""Mimi"" Hassan",23,Cairo`+"\n"+
			`Mona,21,"New Cairo, Egypt"`+"\n")

	c, err := OpenCSV(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	row, err := c.Next()
	if err != nil {
		t.Fatal(err)
	}

	if row[0] != `Mai "Mimi" Hassan` {
		t.Errorf("unexpected name: %s", row[0])
	}

	row, err = c.Next()
	if err != nil {
		t.Fatal(err)
	}

	if row[2] != "New Cairo, Egypt" {
		t.Errorf("unexpected city: %s", row[2])
	}
}

func TestEmptyLines(t *testing.T) {
	filename := createTestCSV(t,
		"Name,Age\nAhmed,20\n\nSara,22\n")

	c, err := OpenCSV(filename)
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
			filename := createTestCSV(t,
				"Name,Age,City\n"+tt.row)

			c, err := OpenCSV(filename)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			_, err = c.Next()
			if err == nil {
				t.Fatal("expected column count error")
			}

			if !strings.Contains(err.Error(), "line 2") {
				t.Errorf("expected line 2 in error, got: %v", err)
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
			filename := createTestCSV(t, tt.content)

			c, err := OpenCSV(filename)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			row, err := c.Next()
			if err != nil {
				t.Fatal(err)
			}

			if row[0] != "Ahmed" {
				t.Errorf("unexpected name: %s", row[0])
			}
		})
	}
}

func TestMalformedQuotes(t *testing.T) {
	filename := createTestCSV(t,
		"Name,Age\n\"Ahmed,20\n")

	c, err := OpenCSV(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	_, err = c.Next()

	if err == nil {
		t.Fatal("expected malformed CSV error")
	}

	if !strings.Contains(err.Error(), "line 2") {
		t.Errorf("expected line 2 in error, got: %v", err)
	}
}

func TestEmptyFile(t *testing.T) {
	filename := createTestCSV(t, "")

	_, err := OpenCSV(filename)
	if err == nil {
		t.Fatal("expected empty file error")
	}
}

func TestHeaderOnly(t *testing.T) {
	filename := createTestCSV(t, "Name,Age\n")

	c, err := OpenCSV(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if len(c.Header()) != 2 {
		t.Fatal("expected 2 header columns")
	}

	_, err = c.Next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestBOM(t *testing.T) {
	filename := createTestCSV(t,
		"\uFEFFName,Age\nAhmed,20\n")

	c, err := OpenCSV(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if c.Header()[0] != "Name" {
		t.Errorf("BOM was not removed: %q", c.Header()[0])
	}
}

func TestMultilineQuotedField(t *testing.T) {
	filename := createTestCSV(t,
		"Name,Description\n"+
			`Ahmed,"First line`+"\n"+
			`Second line"`+"\n")

	c, err := OpenCSV(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	row, err := c.Next()
	if err != nil {
		t.Fatal(err)
	}

	expected := "First line\nSecond line"
	if row[1] != expected {
		t.Errorf("expected %q, got %q", expected, row[1])
	}
}

func TestMissingFile(t *testing.T) {
	_, err := OpenCSV("this_file_does_not_exist.csv")
	if err == nil {
		t.Fatal("expected file not found error")
	}
}
