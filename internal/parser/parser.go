package parser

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
	tokens, err := Lex(input)
	if err != nil {
		return nil, err
	}

	p := &parser{
		tokens: tokens,
		pos:    0,
	}

	return p.parseExpression()
}
