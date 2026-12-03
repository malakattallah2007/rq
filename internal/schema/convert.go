package schema

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Errors returned by this package. Use errors.Is to test for them.
var (
	ErrEmpty        = errors.New("empty value")
	ErrSyntax       = errors.New("invalid syntax")
	ErrRange        = errors.New("value out of range")
	ErrTypeMismatch = errors.New("type mismatch")
	ErrBadOp        = errors.New("unknown operator")
)

// String returns the readable name of a type (used in error messages).
func (t Type) String() string {
	switch t {
	case Int:
		return "Int"
	case Float:
		return "Float"
	case String:
		return "String"
	}
	return fmt.Sprintf("Type(%d)", int(t))
}

// IntValue, FloatValue and StringValue build a Value. The original text S is
// the canonical text of the number.
func IntValue(i int64) Value {
	return Value{Type: Int, I: i, S: strconv.FormatInt(i, 10)}
}

func FloatValue(f float64) Value {
	return Value{Type: Float, F: f, S: strconv.FormatFloat(f, 'g', -1, 64)}
}

func StringValue(s string) Value {
	return Value{Type: String, S: s}
}

// ParseInt converts text to an int64 strictly. No spaces, no empty text.
// A number that does not fit in 64 bits returns an error wrapping ErrRange.
func ParseInt(s string) (int64, error) {
	if err := checkPlain(s); err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, fmt.Errorf("%w: %q does not fit in int64", ErrRange, s)
		}
		return 0, fmt.Errorf("%w: %q is not a whole number", ErrSyntax, s)
	}
	return n, nil
}

// ParseFloat converts text to a float64 strictly. It rejects NaN, Inf,
// infinity, hexadecimal floats, spaces and empty text, and any result that is
// not a finite number.
func ParseFloat(s string) (float64, error) {
	if err := checkPlain(s); err != nil {
		return 0, err
	}
	// Only digits, sign, dot and exponent are allowed. This rejects words
	// such as NaN/Inf/infinity and forms such as 0x1p-2 or 1_000.
	if strings.Trim(s, "0123456789+-.eE") != "" {
		return 0, fmt.Errorf("%w: %q is not a decimal number", ErrSyntax, s)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, fmt.Errorf("%w: %q does not fit in float64", ErrRange, s)
		}
		return 0, fmt.Errorf("%w: %q is not a number", ErrSyntax, s)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("%w: %q is not a finite number", ErrRange, s)
	}
	return f, nil
}

// checkPlain rejects empty text and text with leading/trailing spaces.
func checkPlain(s string) error {
	if s == "" {
		return ErrEmpty
	}
	if strings.TrimSpace(s) != s {
		return fmt.Errorf("%w: %q has extra spaces", ErrSyntax, s)
	}
	return nil
}

// Convert turns text into a Value of the requested type. The original text is
// always kept in Value.S (so 01012345678 is printed exactly as written).
// A String accepts any text, including the empty string.
func Convert(text string, t Type) (Value, error) {
	switch t {
	case Int:
		n, err := ParseInt(text)
		if err != nil {
			return Value{}, err
		}
		return Value{Type: Int, I: n, S: text}, nil
	case Float:
		f, err := ParseFloat(text)
		if err != nil {
			return Value{}, err
		}
		return Value{Type: Float, F: f, S: text}, nil
	case String:
		return Value{Type: String, S: text}, nil
	}
	return Value{}, fmt.Errorf("%w: unknown type %v", ErrTypeMismatch, t)
}

// Infer picks the type of a number in a --where condition or a CSV field:
// Int if it is a valid int64, else Float if it is a valid finite decimal,
// else String. It never fails. It follows the same rule as the CSV reader.
func Infer(text string) Value {
	if v, err := Convert(text, Int); err == nil {
		return v
	}
	if v, err := Convert(text, Float); err == nil {
		return v
	}
	return StringValue(text)
}
