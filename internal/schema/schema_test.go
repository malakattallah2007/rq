package schema

import (
	"errors"
	"testing"
)

func TestParseInt(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int64
		wantErr error
	}{
		{"simple", "22", 22, nil},
		{"negative", "-5", -5, nil},
		{"plus sign", "+5", 5, nil},
		{"leading zeros", "007", 7, nil},
		{"zero", "0", 0, nil},
		{"max int64", "9223372036854775807", 9223372036854775807, nil},
		{"min int64", "-9223372036854775808", -9223372036854775808, nil},
		{"overflow", "9223372036854775808", 0, ErrRange},
		{"underflow", "-9223372036854775809", 0, ErrRange},
		{"huge", "99999999999999999999999", 0, ErrRange},
		{"empty", "", 0, ErrEmpty},
		{"leading space", " 5", 0, ErrSyntax},
		{"trailing space", "5 ", 0, ErrSyntax},
		{"only space", " ", 0, ErrSyntax},
		{"decimal", "5.0", 0, ErrSyntax},
		{"exponent", "1e5", 0, ErrSyntax},
		{"text", "abc", 0, ErrSyntax},
		{"hex", "0x10", 0, ErrSyntax},
		{"underscore", "1_000", 0, ErrSyntax},
		{"sign only", "-", 0, ErrSyntax},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseInt(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ParseInt(%q) error = %v, want %v", tc.in, err, tc.wantErr)
			}
			if err == nil && got != tc.want {
				t.Fatalf("ParseInt(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseFloat(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    float64
		wantErr error
	}{
		{"decimal", "95.5", 95.5, nil},
		{"whole", "87", 87, nil},
		{"negative", "-0.25", -0.25, nil},
		{"plus", "+1.5", 1.5, nil},
		{"exponent", "1e5", 100000, nil},
		{"upper exponent", "2E3", 2000, nil},
		{"trailing zero", "10.50", 10.5, nil},
		{"overflow", "1e999", 0, ErrRange},
		{"NaN", "NaN", 0, ErrSyntax},
		{"nan lower", "nan", 0, ErrSyntax},
		{"Inf", "Inf", 0, ErrSyntax},
		{"+Inf", "+Inf", 0, ErrSyntax},
		{"infinity", "infinity", 0, ErrSyntax},
		{"hex float", "0x1p-2", 0, ErrSyntax},
		{"underscore", "1_0.5", 0, ErrSyntax},
		{"empty", "", 0, ErrEmpty},
		{"spaces", " 1.5", 0, ErrSyntax},
		{"text", "abc", 0, ErrSyntax},
		{"two dots", "1.2.3", 0, ErrSyntax},
		{"dot only", ".", 0, ErrSyntax},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseFloat(tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ParseFloat(%q) error = %v, want %v", tc.in, err, tc.wantErr)
			}
			if err == nil && got != tc.want {
				t.Fatalf("ParseFloat(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestConvertKeepsOriginalText(t *testing.T) {
	tests := []struct {
		in string
		t  Type
	}{
		{"01012345678", Int},
		{"+5", Int},
		{"10.50", Float},
		{"1e5", Float},
		{"007", String},
		{"", String},
		{"  spaced  ", String},
		{"NaN", String},
	}
	for _, tc := range tests {
		v, err := Convert(tc.in, tc.t)
		if err != nil {
			t.Fatalf("Convert(%q, %v) unexpected error: %v", tc.in, tc.t, err)
		}
		if v.S != tc.in || v.Type != tc.t {
			t.Errorf("Convert(%q, %v) = %+v, want S=%q Type=%v", tc.in, tc.t, v, tc.in, tc.t)
		}
	}
}

func TestConvertErrorsAndValues(t *testing.T) {
	if v, _ := Convert("22", Int); v.I != 22 {
		t.Errorf("Int value = %d, want 22", v.I)
	}
	if v, _ := Convert("95.5", Float); v.F != 95.5 {
		t.Errorf("Float value = %v, want 95.5", v.F)
	}
	if _, err := Convert("9223372036854775808", Int); !errors.Is(err, ErrRange) {
		t.Errorf("overflow: err = %v, want ErrRange", err)
	}
	if _, err := Convert("", Int); !errors.Is(err, ErrEmpty) {
		t.Errorf("empty Int: err = %v, want ErrEmpty", err)
	}
	if _, err := Convert("", Float); !errors.Is(err, ErrEmpty) {
		t.Errorf("empty Float: err = %v, want ErrEmpty", err)
	}
	if _, err := Convert("x", Type(99)); !errors.Is(err, ErrTypeMismatch) {
		t.Errorf("unknown type: err = %v, want ErrTypeMismatch", err)
	}
}

func TestInfer(t *testing.T) {
	tests := []struct {
		in   string
		want Type
	}{
		{"20", Int},
		{"+5", Int},
		{"-7", Int},
		{"20.0", Float},
		{"95.5", Float},
		{"1e5", Float},
		{"9223372036854775808", Float}, // too big for int64, still a number
		{"abc", String},
		{"Cairo", String},
		{"", String},
		{"NaN", String},
		{"Inf", String},
		{"infinity", String},
		{" 5", String},
	}
	for _, tc := range tests {
		v := Infer(tc.in)
		if v.Type != tc.want || v.S != tc.in {
			t.Errorf("Infer(%q) = %+v, want type %v with S=%q", tc.in, v, tc.want, tc.in)
		}
	}
}

func TestParseOp(t *testing.T) {
	for _, s := range []string{"=", "!=", "<", ">", "<=", ">="} {
		if op, err := ParseOp(s); err != nil || string(op) != s {
			t.Errorf("ParseOp(%q) = %q, %v", s, op, err)
		}
	}
	for _, s := range []string{"", "==", "<>", "=>", "LIKE", " ="} {
		if _, err := ParseOp(s); !errors.Is(err, ErrBadOp) {
			t.Errorf("ParseOp(%q) error = %v, want ErrBadOp", s, err)
		}
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name    string
		a, b    Value
		want    int
		wantErr error
	}{
		{"int less", IntValue(1), IntValue(2), -1, nil},
		{"int equal", IntValue(2), IntValue(2), 0, nil},
		{"int greater", IntValue(3), IntValue(2), 1, nil},
		{"int extremes", IntValue(9223372036854775807), IntValue(9223372036854775806), 1, nil},
		{"float less", FloatValue(1.5), FloatValue(2.5), -1, nil},
		{"float equal", FloatValue(2.5), FloatValue(2.5), 0, nil},
		{"int vs float equal", IntValue(20), FloatValue(20.0), 0, nil},
		{"int vs float less", IntValue(20), FloatValue(20.5), -1, nil},
		{"float vs int greater", FloatValue(20.5), IntValue(20), 1, nil},
		{"string less", StringValue("Ahmed"), StringValue("Omar"), -1, nil},
		{"string equal", StringValue("Cairo"), StringValue("Cairo"), 0, nil},
		{"string greater", StringValue("b"), StringValue("a"), 1, nil},
		{"case sensitive", StringValue("cairo"), StringValue("Cairo"), 1, nil},
		{"empty strings", StringValue(""), StringValue(""), 0, nil},
		{"empty less", StringValue(""), StringValue("a"), -1, nil},
		{"int vs string", IntValue(20), StringValue("abc"), 0, ErrTypeMismatch},
		{"string vs float", StringValue("abc"), FloatValue(1), 0, ErrTypeMismatch},
		{"NaN", Value{Type: Float, F: nan()}, FloatValue(1), 0, ErrTypeMismatch},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Compare(tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if err == nil && got != tc.want {
				t.Fatalf("Compare = %d, want %d", got, tc.want)
			}
		})
	}
}

func nan() float64 {
	zero := 0.0
	return zero / zero
}

func TestMatchesEveryOperator(t *testing.T) {
	ops := []Op{OpEq, OpNe, OpLt, OpGt, OpLe, OpGe}
	// order: = != < > <= >=
	tests := []struct {
		name string
		a, b Value
		want [6]bool
	}{
		{"int a<b", IntValue(1), IntValue(2), [6]bool{false, true, true, false, true, false}},
		{"int a=b", IntValue(2), IntValue(2), [6]bool{true, false, false, false, true, true}},
		{"int a>b", IntValue(3), IntValue(2), [6]bool{false, true, false, true, false, true}},
		{"float a<b", FloatValue(1.5), FloatValue(2.5), [6]bool{false, true, true, false, true, false}},
		{"float a=b", FloatValue(2.5), FloatValue(2.5), [6]bool{true, false, false, false, true, true}},
		{"float a>b", FloatValue(3.5), FloatValue(2.5), [6]bool{false, true, false, true, false, true}},
		{"int 20 vs float 20.0", IntValue(20), FloatValue(20), [6]bool{true, false, false, false, true, true}},
		{"string a<b", StringValue("a"), StringValue("b"), [6]bool{false, true, true, false, true, false}},
		{"string a=b", StringValue("a"), StringValue("a"), [6]bool{true, false, false, false, true, true}},
		{"string a>b", StringValue("b"), StringValue("a"), [6]bool{false, true, false, true, false, true}},
	}
	for _, tc := range tests {
		for i, op := range ops {
			got, err := Matches(tc.a, op, tc.b)
			if err != nil {
				t.Errorf("%s %s: unexpected error %v", tc.name, op, err)
				continue
			}
			if got != tc.want[i] {
				t.Errorf("%s %s = %v, want %v", tc.name, op, got, tc.want[i])
			}
		}
	}
}

func TestMatchesNumberVersusText(t *testing.T) {
	num := Infer("20")
	txt := StringValue("abc")

	// = and != compare the original text.
	if got, err := Matches(txt, OpEq, num); err != nil || got {
		t.Errorf(`"abc" = 20 -> %v, %v; want false, nil`, got, err)
	}
	if got, err := Matches(txt, OpNe, num); err != nil || !got {
		t.Errorf(`"abc" != 20 -> %v, %v; want true, nil`, got, err)
	}
	// A String "20" equals the number 20 by original text.
	if got, err := Matches(StringValue("20"), OpEq, num); err != nil || !got {
		t.Errorf(`"20" = 20 -> %v, %v; want true, nil`, got, err)
	}
	// Ordering operators return ErrTypeMismatch (age > 20 when age is "abc").
	for _, op := range []Op{OpLt, OpGt, OpLe, OpGe} {
		if _, err := Matches(txt, op, num); !errors.Is(err, ErrTypeMismatch) {
			t.Errorf(`"abc" %s 20: err = %v, want ErrTypeMismatch`, op, err)
		}
		if _, err := Matches(num, op, txt); !errors.Is(err, ErrTypeMismatch) {
			t.Errorf(`20 %s "abc": err = %v, want ErrTypeMismatch`, op, err)
		}
	}
	// Empty CSV field in a numeric comparison.
	if _, err := Matches(StringValue(""), OpGt, num); !errors.Is(err, ErrTypeMismatch) {
		t.Errorf(`"" > 20: err = %v, want ErrTypeMismatch`, err)
	}
}

func TestMatchesBadOperator(t *testing.T) {
	if _, err := Matches(IntValue(1), Op("??"), IntValue(1)); !errors.Is(err, ErrBadOp) {
		t.Errorf("err = %v, want ErrBadOp", err)
	}
}

// The project example: age > 20 AND city = 'Cairo'.
func TestProjectExample(t *testing.T) {
	twenty := Infer("20")
	rows := []struct {
		age  string
		city string
		want bool
	}{
		{"22", "Cairo", true}, // Ahmed
		{"19", "Alex", false}, // Sara
		{"25", "Cairo", true}, // Omar
		{"30", "Giza", false}, // Mona
	}
	for _, r := range rows {
		gt, err := Matches(Infer(r.age), OpGt, twenty)
		if err != nil {
			t.Fatal(err)
		}
		eq, err := Matches(StringValue(r.city), OpEq, StringValue("Cairo"))
		if err != nil {
			t.Fatal(err)
		}
		if (gt && eq) != r.want {
			t.Errorf("age=%s city=%s: got %v, want %v", r.age, r.city, gt && eq, r.want)
		}
	}
}
