package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/malakattallah2007/rq/internal/schema"
)

type Writer interface {
	Header(cols []string) error
	Row(r schema.Row) error
	Close() error
}

func Text(v schema.Value) string {
	if v.S != "" {
		return v.S
	}
	switch v.Type {
	case schema.Int:
		return strconv.FormatInt(v.I, 10)
	case schema.Float:
		return strconv.FormatFloat(v.F, 'g', -1, 64)
	}
	return v.S
}

func strs(r schema.Row) []string {
	s := make([]string, len(r))
	for i, v := range r {
		s[i] = Text(v)
	}
	return s
}

func checkRow(r schema.Row, cols int) error {
	if len(r) != cols {
		return fmt.Errorf("row has %d values but %d columns", len(r), cols)
	}
	return nil
}

func New(format string, w io.Writer) (Writer, error) {
	switch format {
	case "table":
		return &tableWriter{w: w}, nil
	case "csv":
		return &csvWriter{w: csv.NewWriter(w)}, nil
	case "json":
		return &jsonWriter{w: w}, nil
	}
	return nil, fmt.Errorf("unknown format %q (use table, csv or json)", format)
}

type tableWriter struct {
	w    io.Writer
	cols []string
	rows [][]string
}

func (t *tableWriter) Header(cols []string) error {
	t.cols = cols
	return nil
}

func (t *tableWriter) Row(r schema.Row) error {
	if err := checkRow(r, len(t.cols)); err != nil {
		return err
	}
	t.rows = append(t.rows, strs(r))
	return nil
}

func (t *tableWriter) Close() error {
	widths := make([]int, len(t.cols))
	for i, c := range t.cols {
		widths[i] = utf8.RuneCountInString(c)
	}
	for _, r := range t.rows {
		for i, c := range r {
			if n := utf8.RuneCountInString(c); n > widths[i] {
				widths[i] = n
			}
		}
	}
	line := func(cells []string) {
		parts := make([]string, len(cells))
		for i, c := range cells {
			parts[i] = c + strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c))
		}
		fmt.Fprintln(t.w, strings.TrimRight(strings.Join(parts, "  "), " "))
	}
	line(t.cols)
	for _, r := range t.rows {
		line(r)
	}
	return nil
}

type csvWriter struct {
	w    *csv.Writer
	cols int
}

func (c *csvWriter) Header(cols []string) error {
	c.cols = len(cols)
	return c.w.Write(cols)
}

func (c *csvWriter) Row(r schema.Row) error {
	if err := checkRow(r, c.cols); err != nil {
		return err
	}
	return c.w.Write(strs(r))
}

func (c *csvWriter) Close() error {
	c.w.Flush()
	return c.w.Error()
}

type jsonWriter struct {
	w    io.Writer
	n    int
	cols int
}

func (j *jsonWriter) Header(cols []string) error {
	j.cols = len(cols)
	b, err := json.Marshal(cols)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(j.w, `{"columns":%s,"rows":[`, b)
	return err
}

func (j *jsonWriter) Row(r schema.Row) error {
	if err := checkRow(r, j.cols); err != nil {
		return err
	}
	b, err := json.Marshal(strs(r))
	if err != nil {
		return err
	}
	sep := ""
	if j.n > 0 {
		sep = ","
	}
	j.n++
	_, err = fmt.Fprintf(j.w, "%s%s", sep, b)
	return err
}

func (j *jsonWriter) Close() error {
	_, err := fmt.Fprintln(j.w, `],"error":null}`)
	return err
}
