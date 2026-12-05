package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/malakattallah2007/rq/internal/eval"
	"github.com/malakattallah2007/rq/internal/output"
	"github.com/malakattallah2007/rq/internal/parser"
	"github.com/malakattallah2007/rq/internal/reader"
	"github.com/malakattallah2007/rq/internal/schema"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "--help" || os.Args[1] == "-h" {
		fmt.Fprintln(os.Stderr, "usage: rq <file> --select cols --where cond --format table|csv|json")
		os.Exit(1)
	}
	file := os.Args[1]
	fs := flag.NewFlagSet("rq", flag.ExitOnError)
	sel := fs.String("select", "", "columns")
	where := fs.String("where", "", "condition")
	format := fs.String("format", "table", "table|csv|json")
	fs.Parse(os.Args[2:])
	os.Exit(run(file, *sel, *where, *format))
}

func openReader(path string) (reader.Reader, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv":
		return reader.NewCSV(path)
	case ".rqb":
		return reader.NewBinary(path)
	}
	return nil, fmt.Errorf("unsupported file type %q", filepath.Ext(path))
}

func fail(code int, err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return code
}

type rowWriter struct{ w output.Writer }

func (a rowWriter) WriteRow(r schema.Row) error { return a.w.Row(r) }

func exitCode(err error) int {
	var ce *eval.ColumnError
	var ve *eval.ValueError
	if errors.As(err, &ce) && ce.Where == "select" {
		return 1
	}
	if errors.As(err, &ce) || errors.As(err, &ve) {
		return 2
	}
	return 1
}

func run(file, sel, where, format string) int {
	rd, err := openReader(file)
	if err != nil {
		return fail(1, err)
	}
	defer rd.Close()

	var ast parser.Node
	if where != "" {
		if ast, err = parser.Parse(where); err != nil {
			return fail(2, err)
		}
	}

	var selCols []string
	if sel != "" {
		selCols = strings.Split(sel, ",")
	}
	q, err := eval.Prepare(rd.Schema(), ast, selCols)
	if err != nil {
		return fail(exitCode(err), err)
	}

	w, err := output.New(format, os.Stdout)
	if err != nil {
		return fail(1, err)
	}
	if err := w.Header(q.Header()); err != nil {
		return fail(1, err)
	}
	if err := q.Run(rd, rowWriter{w}); err != nil {
		return fail(exitCode(err), err)
	}
	if err := w.Close(); err != nil {
		return fail(1, err)
	}
	return 0
}
