// Package eval is Role 6: it walks the AST built by Role 5 for every row,
// returns true/false, projects the requested columns, and sends rows to output.
//
// Pipeline for one query:
//
//	Prepare() -> checks columns, operators and literals BEFORE any row is read
//	Run()     -> loop: read row -> Match (evaluate) -> Project -> write
//
// All comparing is done by Role 4: schema.Matches(rowValue, op, literal).
// This package only adds the AST walk (AND / OR / NOT), the checks and the loop.
//
// ASSUMPTIONS (change only the lines marked ADAPT):
//   - Role 5 AST (package parser): Node interface; And{Left,Right}, Or{Left,Right},
//     Not{Child}, Compare{Column, Op, Value string; Quoted bool}.
//   - Readers return schema.Row (a []schema.Value) and io.EOF at the end.
package eval

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/malakattallah2007/rq/internal/parser" // ADAPT: parser package path
	"github.com/malakattallah2007/rq/internal/schema"
)

// RowReader is the common reader interface (Role 2 CSV / Role 3 binary).
type RowReader interface {
	Next() (schema.Row, error) // io.EOF when there are no more rows
}

// RowWriter receives the projected rows (Role 1 output: table / CSV / JSON).
type RowWriter interface {
	WriteRow(schema.Row) error
}

// MismatchPolicy is the answer to Role 4's open decision: what to do when a row
// value cannot be compared (schema.ErrTypeMismatch), e.g. age > 20 but age = abc.
type MismatchPolicy int

const (
	// StopOnMismatch ends the query with an error (exit code 1). Default.
	StopOnMismatch MismatchPolicy = iota
	// SkipOnMismatch drops that row and continues; it is counted in Skipped().
	SkipOnMismatch
)

// ---------- errors ----------

// ColumnError: a column used in --where or --select is not in the schema.
type ColumnError struct {
	Column string
	Where  string // "condition" or "select"
}

func (e *ColumnError) Error() string {
	return fmt.Sprintf("unknown column %q in %s", e.Column, e.Where)
}

// ValueError: the literal or operator in a condition is not usable.
type ValueError struct {
	Column, Value, Reason string
}

func (e *ValueError) Error() string {
	return fmt.Sprintf("invalid value %q for column %q: %s", e.Value, e.Column, e.Reason)
}

// RowError: one data row cannot be evaluated. It wraps the Role 4 error, so
// errors.Is(err, schema.ErrTypeMismatch) works.
type RowError struct {
	Row    int // 1-based data row number (header not counted)
	Column string
	Err    error
}

func (e *RowError) Error() string {
	if e.Column == "" {
		return fmt.Sprintf("row %d: %v", e.Row, e.Err)
	}
	return fmt.Sprintf("row %d, column %q: %v", e.Row, e.Column, e.Err)
}

func (e *RowError) Unwrap() error { return e.Err }

// ---------- query ----------

// pred evaluates one row. The AST is compiled once into a tree of these, so
// per-row work never looks up column names or converts literals again.
type pred func(row schema.Row) (bool, error)

// Query is a validated, ready-to-run query.
type Query struct {
	// OnMismatch can be changed before Run. Default: StopOnMismatch.
	OnMismatch MismatchPolicy

	ncols   int
	where   pred  // nil = keep every row
	selIdx  []int // output columns, in requested order
	header  []string
	rowNum  int
	scanned int
	matched int
	skipped int
}

// Prepare checks everything that needs no data: every column in the condition
// and in selectCols exists, every operator is valid, every literal is usable.
// Call it first; read rows only if it succeeds.
// where may be nil (no --where). selectCols empty means all columns.
func Prepare(cols []schema.Column, where parser.Node, selectCols []string) (*Query, error) {
	q := &Query{ncols: len(cols)}

	if where != nil {
		p, err := compile(cols, where)
		if err != nil {
			return nil, err
		}
		q.where = p
	}

	if len(selectCols) == 0 {
		for i, c := range cols {
			q.selIdx = append(q.selIdx, i)
			q.header = append(q.header, c.Name)
		}
		return q, nil
	}
	for _, name := range selectCols {
		name = strings.TrimSpace(name)
		i := indexOf(cols, name)
		if i < 0 {
			return nil, &ColumnError{Column: name, Where: "select"}
		}
		q.selIdx = append(q.selIdx, i)
		q.header = append(q.header, name)
	}
	return q, nil
}

// Header returns the output column names (after projection).
func (q *Query) Header() []string { return q.header }

// Stats returns rows read, rows kept and rows skipped so far.
func (q *Query) Stats() (scanned, matched, skipped int) {
	return q.scanned, q.matched, q.skipped
}

// Match evaluates the condition for one row.
func (q *Query) Match(row schema.Row) (bool, error) {
	if len(row) != q.ncols {
		return false, &RowError{Row: q.rowNum,
			Err: fmt.Errorf("expected %d columns, got %d", q.ncols, len(row))}
	}
	if q.where == nil {
		return true, nil
	}
	ok, err := q.where(row)
	var re *RowError
	if errors.As(err, &re) && re.Row == 0 {
		re.Row = q.rowNum
	}
	return ok, err
}

// Project keeps only the selected columns, in the requested order.
func (q *Query) Project(row schema.Row) schema.Row {
	out := make(schema.Row, len(q.selIdx))
	for i, idx := range q.selIdx {
		out[i] = row[idx]
	}
	return out
}

// Run is the main loop: read row, evaluate, project, send to output.
// One row is in memory at a time. It stops at the first reader error, writer
// error or evaluation error (a type mismatch may be skipped, see MismatchPolicy).
func (q *Query) Run(r RowReader, w RowWriter) error {
	for {
		row, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		q.rowNum++
		q.scanned++

		ok, err := q.Match(row)
		if err != nil {
			if q.OnMismatch == SkipOnMismatch && errors.Is(err, schema.ErrTypeMismatch) {
				q.skipped++
				continue
			}
			return err
		}
		if !ok {
			continue
		}
		q.matched++
		if err := w.WriteRow(q.Project(row)); err != nil {
			return err
		}
	}
}

// ---------- AST -> predicate ----------

func indexOf(cols []schema.Column, name string) int {
	for i, c := range cols {
		if c.Name == name {
			return i
		}
	}
	return -1
}

func compile(cols []schema.Column, n parser.Node) (pred, error) {
	// ADAPT: remove the pointer or the value cases if your parser uses only one.
	switch v := n.(type) {
	case parser.And:
		return compileBin(cols, v.Left, v.Right, true)
	case *parser.And:
		return compileBin(cols, v.Left, v.Right, true)
	case parser.Or:
		return compileBin(cols, v.Left, v.Right, false)
	case *parser.Or:
		return compileBin(cols, v.Left, v.Right, false)
	case parser.Not:
		return compileNot(cols, v.Child)
	case *parser.Not:
		return compileNot(cols, v.Child)
	case parser.Compare:
		return compileCmp(cols, v)
	case *parser.Compare:
		return compileCmp(cols, *v)
	}
	return nil, fmt.Errorf("unsupported expression node %T", n)
}

func compileBin(cols []schema.Column, l, r parser.Node, isAnd bool) (pred, error) {
	lp, err := compile(cols, l)
	if err != nil {
		return nil, err
	}
	rp, err := compile(cols, r)
	if err != nil {
		return nil, err
	}
	if isAnd {
		return func(row schema.Row) (bool, error) { // stops early when left is false
			a, err := lp(row)
			if err != nil || !a {
				return false, err
			}
			return rp(row)
		}, nil
	}
	return func(row schema.Row) (bool, error) { // stops early when left is true
		a, err := lp(row)
		if err != nil {
			return false, err
		}
		if a {
			return true, nil
		}
		return rp(row)
	}, nil
}

func compileNot(cols []schema.Column, c parser.Node) (pred, error) {
	cp, err := compile(cols, c)
	if err != nil {
		return nil, err
	}
	return func(row schema.Row) (bool, error) {
		a, err := cp(row)
		if err != nil {
			return false, err // an error is never turned into true by NOT
		}
		return !a, nil
	}, nil
}

func compileCmp(cols []schema.Column, c parser.Compare) (pred, error) {
	idx := indexOf(cols, c.Column)
	if idx < 0 {
		return nil, &ColumnError{Column: c.Column, Where: "condition"}
	}
	op, err := schema.ParseOp(c.Op)
	if err != nil {
		return nil, &ValueError{Column: c.Column, Value: c.Op, Reason: "unknown operator"}
	}

	// Literal, as Role 4 describes: quoted -> String, unquoted -> Infer.
	var lit schema.Value
	if c.Quoted {
		lit = schema.StringValue(c.Value)
	} else {
		lit = schema.Infer(c.Value)
		if lit.Type == schema.String {
			return nil, &ValueError{Column: c.Column, Value: c.Value,
				Reason: "text must be written in quotes, e.g. 'text'"}
		}
	}
	// A column that is really numeric (binary file) cannot be compared with text.
	// CSV columns are all declared String, so this check does not apply to them;
	// their cells are checked row by row by schema.Matches.
	if cols[idx].Type != schema.String && lit.Type == schema.String {
		return nil, &ValueError{Column: c.Column, Value: c.Value,
			Reason: "numeric column needs a number, not quoted text"}
	}

	name := cols[idx].Name
	return func(row schema.Row) (bool, error) {
		ok, err := schema.Matches(row[idx], op, lit)
		if err != nil {
			return false, &RowError{Column: name, Err: err} // Row number added in Match
		}
		return ok, nil
	}, nil
}
