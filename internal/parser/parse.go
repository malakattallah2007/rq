package parser

import (
	"errors"
	"fmt"
)

type parser struct {
	tokens []Token
	pos    int
}

func (p *parser) current() Token {
	return p.tokens[p.pos]
}

func (p *parser) advance() {
	if p.pos < len(p.tokens)-1 {
		p.pos++
	}
}
func (p *parser) parseExpression() (Node, error) {
	return p.parseOr()
}
func (p *parser) parseOr() (Node, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}

	for p.current().Type == TokenOr {
		p.advance()

		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}

		left = Or{
			L: left,
			R: right,
		}
	}

	return left, nil
}
func (p *parser) parseAnd() (Node, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}

	for p.current().Type == TokenAnd {
		p.advance()

		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}

		left = And{
			L: left,
			R: right,
		}
	}

	return left, nil
}
func (p *parser) parseNot() (Node, error) {
	if p.current().Type == TokenNot {
		p.advance()

		x, err := p.parseNot()
		if err != nil {
			return nil, err
		}

		return Not{X: x}, nil
	}

	return p.parsePrimary()
}
func (p *parser) parsePrimary() (Node, error) {
	if p.current().Type == TokenLParen {
		p.advance()

		node, err := p.parseExpression()
		if err != nil {
			return nil, err
		}

		if p.current().Type != TokenRParen {
			return nil, fmt.Errorf("expected ) at character %d", p.current().Pos)
		}

		p.advance()
		return node, nil
	}

	return p.parseComparison()
}
func (p *parser) parseComparison() (Node, error) {
	if p.current().Type != TokenIdentifier {
		return nil, errors.New("expected column")
	}

	column := p.current().Value
	p.advance()

	switch p.current().Type {
	case TokenEqual, TokenNotEqual,
		TokenLess, TokenLessEqual,
		TokenGreater, TokenGreaterEqual:
	default:
		return nil, fmt.Errorf(
			"expected comparison operator at character %d",
			p.current().Pos,
		)
	}

	op := p.current().Value
	p.advance()

	quoted := false

	switch p.current().Type {

	case TokenString:
		quoted = true

	case TokenNumber:
		quoted = false

	case TokenIdentifier:
		return nil, fmt.Errorf(
			"string values must be quoted at character %d",
			p.current().Pos,
		)

	default:
		return nil, fmt.Errorf(
			"expected value after %s at character %d",
			op,
			p.current().Pos,
		)
	}

	value := p.current().Value
	p.advance()

	return Compare{
		Column: column,
		Op:     op,
		Value:  value,
		Quoted: quoted,
	}, nil
}
