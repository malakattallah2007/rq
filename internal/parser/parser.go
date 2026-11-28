package parser

import "errors"

type Node interface{}

type Compare struct {
	Column string
	Op     string
	Value  string
}

type And struct{ L, R Node }
type Or struct{ L, R Node }
type Not struct{ X Node }

func Parse(input string) (Node, error) {
	return nil, errors.New("not implemented")
}
