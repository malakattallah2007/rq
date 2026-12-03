package schema

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// Op is a comparison operator.
type Op string

const (
	OpEq Op = "="
	OpNe Op = "!="
	OpLt Op = "<"
	OpGt Op = ">"
	OpLe Op = "<="
	OpGe Op = ">="
)

// ParseOp checks that s is one of = != < > <= >=.
func ParseOp(s string) (Op, error) {
	switch op := Op(s); op {
	case OpEq, OpNe, OpLt, OpGt, OpLe, OpGe:
		return op, nil
	}
	return "", fmt.Errorf("%w: %q", ErrBadOp, s)
}

func isNumber(v Value) bool { return v.Type == Int || v.Type == Float }

func sign(c int) int {
	switch {
	case c < 0:
		return -1
	case c > 0:
		return 1
	}
	return 0
}

// Compare returns -1, 0 or +1 if a is less than, equal to or greater than b.
//
//	Int   with Int    : exact int64 comparison
//	Int   with Float  : both as float64 (20 equals 20.0)
//	Float with Float  : float64 comparison
//	String with String: byte comparison, case sensitive
//	number with String: ErrTypeMismatch
func Compare(a, b Value) (int, error) {
	switch {
	case a.Type == Int && b.Type == Int:
		switch {
		case a.I < b.I:
			return -1, nil
		case a.I > b.I:
			return 1, nil
		}
		return 0, nil
	case isNumber(a) && isNumber(b):
		x, y := toFloat(a), toFloat(b)
		if math.IsNaN(x) || math.IsNaN(y) {
			return 0, fmt.Errorf("%w: NaN cannot be compared", ErrTypeMismatch)
		}
		switch {
		case x < y:
			return -1, nil
		case x > y:
			return 1, nil
		}
		return 0, nil
	case a.Type == String && b.Type == String:
		return sign(strings.Compare(a.S, b.S)), nil
	}
	return 0, fmt.Errorf("%w: cannot compare %v with %v", ErrTypeMismatch, a.Type, b.Type)
}

func toFloat(v Value) float64 {
	if v.Type == Int {
		return float64(v.I)
	}
	return v.F
}

// Matches reports whether "a op b" is true. This is the function the
// evaluator calls for each Compare node.
//
// For a number against a String: "=" and "!=" compare the original text S
// (so age = "abc" is simply false); "<", ">", "<=", ">=" return
// ErrTypeMismatch and the evaluator decides what to do with the row.
func Matches(a Value, op Op, b Value) (bool, error) {
	c, err := Compare(a, b)
	if err != nil {
		if errors.Is(err, ErrTypeMismatch) && (op == OpEq || op == OpNe) {
			if op == OpEq {
				return a.S == b.S, nil
			}
			return a.S != b.S, nil
		}
		return false, err
	}
	switch op {
	case OpEq:
		return c == 0, nil
	case OpNe:
		return c != 0, nil
	case OpLt:
		return c < 0, nil
	case OpGt:
		return c > 0, nil
	case OpLe:
		return c <= 0, nil
	case OpGe:
		return c >= 0, nil
	}
	return false, fmt.Errorf("%w: %q", ErrBadOp, string(op))
}
