package schema

type Type int

const (
	Int Type = iota
	Float
	String
)

type Column struct {
	Name string
	Type Type
}

type Value struct {
	Type Type
	I    int64
	F    float64
	S    string
}

type Row []Value
