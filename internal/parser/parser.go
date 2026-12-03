package parser

import "fmt"

type Node interface{}

type Compare struct {
	Column string
	Op     string
	Value  string
	Quoted bool
}

type And struct{ L, R Node }
type Or struct{ L, R Node }
type Not struct{ X Node }

func Parse(input string) (Node, error) {
	tokens, err := Lex(input)
	if err != nil {
		return nil, err
	}

	p := &parser{
		tokens: tokens,
		pos:    0,
	}

	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.current().Type != TokenEOF {
		return nil, fmt.Errorf(
			"unexpected token %q at character %d",
			p.current().Value,
			p.current().Pos,
		)
	}

	return node, nil
}
