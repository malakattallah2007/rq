package main

import (
	"flag"
	"fmt"
	"io"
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

func names(sel string, cols []schema.Column) []string {
	if sel == "" {
		out := make([]string, len(cols))
		for i, c := range cols {
			out[i] = c.Name
		}
		return out
	}
	parts := strings.Split(sel, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func fail(code int, err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return code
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

	cols := rd.Schema()
	sels := names(sel, cols)
	w, err := output.New(format, os.Stdout)
	if err != nil {
		return fail(1, err)
	}
	if err := w.Header(sels); err != nil {
		return fail(1, err)
	}

	for {
		row, err := rd.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fail(1, err)
		}
		ok := true
		if ast != nil {
			if ok, err = eval.Match(ast, cols, row); err != nil {
				return fail(2, err)
			}
		}
		if ok {
			if err := w.Row(eval.Project(sels, cols, row)); err != nil {
				return fail(1, err)
			}
		}
	}
	if err := w.Close(); err != nil {
		return fail(1, err)
	}
	return 0
}
