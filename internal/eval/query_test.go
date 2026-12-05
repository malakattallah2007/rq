package eval

import (
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/malakattallah2007/rq/internal/parser"
	"github.com/malakattallah2007/rq/internal/schema"
)

// Data from the team plan:
//
//	name  age city
//	Ahmed 22  Cairo
//	Sara  19  Alex
//	Omar  25  Cairo
//	Mona  30  Giza
//
// The CSV reader declares every column String, but each cell has its own type
// (schema.Infer), so the test rows are built the same way.
var cols = []schema.Column{
	{Name: "name", Type: schema.String},
	{Name: "age", Type: schema.String},
	{Name: "city", Type: schema.String},
}

func csvRow(cells ...string) schema.Row {
	r := make(schema.Row, len(cells))
	for i, c := range cells {
		r[i] = schema.Infer(c)
	}
	return r
}

var rows = []schema.Row{
	csvRow("Ahmed", "22", "Cairo"),
	csvRow("Sara", "19", "Alex"),
	csvRow("Omar", "25", "Cairo"),
	csvRow("Mona", "30", "Giza"),
}

type sliceReader struct {
	rows []schema.Row
	i    int
}

func (r *sliceReader) Next() (schema.Row, error) {
	if r.i >= len(r.rows) {
		return nil, io.EOF
	}
	r.i++
	return r.rows[r.i-1], nil
}

type sliceWriter struct{ out []schema.Row }

func (w *sliceWriter) WriteRow(r schema.Row) error { w.out = append(w.out, r); return nil }

// AST helpers.
func cmp(col, op, val string, quoted bool) parser.Node {
	return parser.Compare{Column: col, Op: op, Value: val, Quoted: quoted}
}
func and(l, r parser.Node) parser.Node { return parser.And{L: l, R: r} }
func or(l, r parser.Node) parser.Node  { return parser.Or{L: l, R: r} }
func not(c parser.Node) parser.Node    { return parser.Not{X: c} }

func names(t *testing.T, where parser.Node) []string {
	t.Helper()
	q, err := Prepare(cols, where, []string{"name"})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	w := &sliceWriter{}
	if err := q.Run(&sliceReader{rows: rows}, w); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var out []string
	for _, r := range w.out {
		out = append(out, r[0].S)
	}
	return out
}

func TestFiltering(t *testing.T) {
	age20 := cmp("age", ">", "20", false)
	cairo := cmp("city", "=", "Cairo", true)

	tests := []struct {
		name  string
		where parser.Node
		want  []string // hand-computed
	}{
		{"no condition", nil, []string{"Ahmed", "Sara", "Omar", "Mona"}},
		{"plan example AND", and(age20, cairo), []string{"Ahmed", "Omar"}},
		{"OR", or(cmp("age", "<", "20", false), cairo), []string{"Ahmed", "Sara", "Omar"}},
		{"NOT", not(age20), []string{"Sara"}},
		{"NOT of AND", not(and(age20, cairo)), []string{"Sara", "Mona"}},
		{"AND inside OR", or(and(age20, cairo), cmp("name", "=", "Sara", true)), []string{"Ahmed", "Sara", "Omar"}},
		{"(OR) AND", and(or(cmp("age", "<", "20", false), cmp("age", ">", "28", false)), cmp("city", "!=", "Cairo", true)), []string{"Sara", "Mona"}},
		{"NOT NOT", not(not(cairo)), []string{"Ahmed", "Omar"}},
		{"<=", cmp("age", "<=", "22", false), []string{"Ahmed", "Sara"}},
		{">=", cmp("age", ">=", "25", false), []string{"Omar", "Mona"}},
		{"= number", cmp("age", "=", "19", false), []string{"Sara"}},
		{"decimal literal", cmp("age", ">", "24.5", false), []string{"Omar", "Mona"}},
		{"negative number", cmp("age", ">", "-5", false), []string{"Ahmed", "Sara", "Omar", "Mona"}},
		{"string order", cmp("name", "<", "N", true), []string{"Ahmed", "Mona"}},
		{"case sensitive", cmp("city", "=", "cairo", true), nil},
		{"no match", cmp("age", ">", "100", false), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := names(t, tc.where); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestProjection(t *testing.T) {
	q, err := Prepare(cols, cmp("name", "=", "Omar", true), []string{"city", "name"})
	if err != nil {
		t.Fatal(err)
	}
	w := &sliceWriter{}
	if err := q.Run(&sliceReader{rows: rows}, w); err != nil {
		t.Fatal(err)
	}
	if len(w.out) != 1 || w.out[0][0].S != "Cairo" || w.out[0][1].S != "Omar" {
		t.Errorf("got %v", w.out)
	}
	if !reflect.DeepEqual(q.Header(), []string{"city", "name"}) {
		t.Errorf("header %v", q.Header())
	}
	all, _ := Prepare(cols, nil, nil)
	if !reflect.DeepEqual(all.Header(), []string{"name", "age", "city"}) {
		t.Errorf("select all header %v", all.Header())
	}
}

func TestOriginalTextKept(t *testing.T) {
	// 007 is read as a number but must be printed exactly as written.
	c := []schema.Column{{Name: "code", Type: schema.String}}
	q, _ := Prepare(c, cmp("code", "=", "007", true), nil)
	w := &sliceWriter{}
	_ = q.Run(&sliceReader{rows: []schema.Row{csvRow("007"), csvRow("7")}}, w)
	if len(w.out) != 1 || w.out[0][0].S != "007" {
		t.Errorf("got %v", w.out)
	}
}

func TestPrepareErrors(t *testing.T) {
	var ce *ColumnError
	var ve *ValueError

	_, err := Prepare(cols, cmp("salary", ">", "1", false), nil)
	if !errors.As(err, &ce) || ce.Where != "condition" {
		t.Errorf("unknown condition column: %v", err)
	}
	_, err = Prepare(cols, and(cmp("age", ">", "1", false), not(cmp("zzz", "=", "1", false))), nil)
	if !errors.As(err, &ce) {
		t.Errorf("nested unknown column: %v", err)
	}
	_, err = Prepare(cols, nil, []string{"name", "nope"})
	if !errors.As(err, &ce) || ce.Where != "select" {
		t.Errorf("unknown select column: %v", err)
	}
	_, err = Prepare(cols, cmp("city", "=", "Cairo", false), nil) // unquoted text
	if !errors.As(err, &ve) {
		t.Errorf("unquoted text: %v", err)
	}
	_, err = Prepare(cols, cmp("age", "~", "1", false), nil)
	if !errors.As(err, &ve) {
		t.Errorf("bad operator: %v", err)
	}
	// binary-file style schema: a real Int column cannot be compared with text
	typed := []schema.Column{{Name: "age", Type: schema.Int}}
	_, err = Prepare(typed, cmp("age", ">", "abc", true), nil)
	if !errors.As(err, &ve) {
		t.Errorf("text on Int column: %v", err)
	}
	if _, err = Prepare(typed, cmp("age", ">", "20", false), nil); err != nil {
		t.Errorf("number on Int column must work: %v", err)
	}
}

func TestTypeMismatchStops(t *testing.T) {
	bad := []schema.Row{csvRow("Ahmed", "22", "Cairo"), csvRow("Sara", "abc", "Alex")}
	q, _ := Prepare(cols, cmp("age", ">", "20", false), nil)
	err := q.Run(&sliceReader{rows: bad}, &sliceWriter{})
	var re *RowError
	if !errors.As(err, &re) || re.Row != 2 || re.Column != "age" {
		t.Fatalf("want RowError row 2 column age, got %v", err)
	}
	if !errors.Is(err, schema.ErrTypeMismatch) {
		t.Errorf("must wrap ErrTypeMismatch: %v", err)
	}
}

func TestTypeMismatchSkip(t *testing.T) {
	data := []schema.Row{
		csvRow("Ahmed", "22", "Cairo"),
		csvRow("Sara", "", "Alex"), // empty cell
		csvRow("Omar", "abc", "Cairo"),
		csvRow("Mona", "30", "Giza"),
	}
	q, _ := Prepare(cols, cmp("age", ">", "20", false), []string{"name"})
	q.OnMismatch = SkipOnMismatch
	w := &sliceWriter{}
	if err := q.Run(&sliceReader{rows: data}, w); err != nil {
		t.Fatal(err)
	}
	if len(w.out) != 2 || w.out[0][0].S != "Ahmed" || w.out[1][0].S != "Mona" {
		t.Errorf("got %v", w.out)
	}
	if s, m, k := q.Stats(); s != 4 || m != 2 || k != 2 {
		t.Errorf("stats %d/%d/%d", s, m, k)
	}
}

func TestEqualityWithTextIsNotAnError(t *testing.T) {
	// Role 4 rule: "abc" = 20 is false, "abc" != 20 is true (compared as text).
	q, _ := Prepare(cols, cmp("age", "=", "20", false), nil)
	ok, err := q.Match(csvRow("X", "abc", "Y"))
	if err != nil || ok {
		t.Errorf("= : ok=%v err=%v", ok, err)
	}
}

func TestShortRowIsAnErrorNotAPanic(t *testing.T) {
	q, _ := Prepare(cols, cmp("age", ">", "20", false), nil)
	err := q.Run(&sliceReader{rows: []schema.Row{csvRow("X", "5")}}, &sliceWriter{})
	var re *RowError
	if !errors.As(err, &re) || re.Row != 1 {
		t.Errorf("got %v", err)
	}
}

func TestNotDoesNotHideErrors(t *testing.T) {
	q, _ := Prepare(cols, not(cmp("age", ">", "20", false)), nil)
	if _, err := q.Match(csvRow("X", "abc", "Y")); !errors.Is(err, schema.ErrTypeMismatch) {
		t.Errorf("got %v", err)
	}
}

func TestShortCircuit(t *testing.T) {
	// AND: left false -> the bad age on the right is never compared.
	q, _ := Prepare(cols, and(cmp("city", "=", "Cairo", true), cmp("age", ">", "1", false)), nil)
	if ok, err := q.Match(csvRow("X", "bad", "Giza")); err != nil || ok {
		t.Errorf("AND: ok=%v err=%v", ok, err)
	}
	// OR: left true -> the bad age on the right is never compared.
	q, _ = Prepare(cols, or(cmp("city", "=", "Giza", true), cmp("age", ">", "1", false)), nil)
	if ok, err := q.Match(csvRow("X", "bad", "Giza")); err != nil || !ok {
		t.Errorf("OR: ok=%v err=%v", ok, err)
	}
}

type failReader struct{}

func (failReader) Next() (schema.Row, error) { return nil, errors.New("line 3: wrong column count") }

func TestReaderErrorIsPassedUp(t *testing.T) {
	q, _ := Prepare(cols, nil, nil)
	if err := q.Run(failReader{}, &sliceWriter{}); err == nil {
		t.Error("reader error was swallowed")
	}
}

// Real parser -> evaluator: the example from the team plan.
func TestWithRealParser(t *testing.T) {
	tests := []struct {
		cond string
		want []string
	}{
		{"age > 20 AND city = 'Cairo'", []string{"Ahmed", "Omar"}},
		{"NOT (age > 20)", []string{"Sara"}},
		{"age < 20 OR city = 'Giza'", []string{"Sara", "Mona"}},
		{"(age < 20 OR age > 28) AND city != 'Cairo'", []string{"Sara", "Mona"}},
	}
	for _, tc := range tests {
		ast, err := parser.Parse(tc.cond)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tc.cond, err)
		}
		if got := names(t, ast); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: got %v, want %v", tc.cond, got, tc.want)
		}
	}
}
