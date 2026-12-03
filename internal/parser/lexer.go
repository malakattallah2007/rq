package parser

type TokenType int

const (
	TokenIdentifier TokenType = iota
	TokenNumber
	TokenString

	TokenEqual
	TokenNotEqual
	TokenLess
	TokenLessEqual
	TokenGreater
	TokenGreaterEqual

	TokenAnd
	TokenOr
	TokenNot

	TokenLParen
	TokenRParen

	TokenEOF
)

type Token struct {
	Type  TokenType
	Value string
	Pos   int
}

func Lex(input string) ([]Token, error) {
	var tokens []Token

	for i := 0; i < len(input); {

		if input[i] == ' ' || input[i] == '\t' || input[i] == '\n' {
			i++
			continue
		}

		ch := input[i]
		if isLetter(ch) {
			start := i

			for i < len(input) && (isLetter(input[i]) || isDigit(input[i])) {
				i++
			}

			word := input[start:i]

			switch word {
			case "AND":
				tokens = append(tokens, Token{
					Type:  TokenAnd,
					Value: word,
					Pos:   start,
				})

			case "OR":
				tokens = append(tokens, Token{
					Type:  TokenOr,
					Value: word,
					Pos:   start,
				})

			case "NOT":
				tokens = append(tokens, Token{
					Type:  TokenNot,
					Value: word,
					Pos:   start,
				})

			default:
				tokens = append(tokens, Token{
					Type:  TokenIdentifier,
					Value: word,
					Pos:   start,
				})
			}

			continue
		}
		if isDigit(ch) {
			start := i

			for i < len(input) && (isDigit(input[i]) || input[i] == '.') {
				i++
			}

			tokens = append(tokens, Token{
				Type:  TokenNumber,
				Value: input[start:i],
				Pos:   start,
			})

			continue
		}
		switch ch {

		case '=':
			tokens = append(tokens, Token{
				Type:  TokenEqual,
				Value: "=",
				Pos:   i,
			})
			i++

		case '!':
			if i+1 < len(input) && input[i+1] == '=' {
				tokens = append(tokens, Token{
					Type:  TokenNotEqual,
					Value: "!=",
					Pos:   i,
				})
				i += 2
			}

		case '<':
			if i+1 < len(input) && input[i+1] == '=' {
				tokens = append(tokens, Token{
					Type:  TokenLessEqual,
					Value: "<=",
					Pos:   i,
				})
				i += 2
			} else {
				tokens = append(tokens, Token{
					Type:  TokenLess,
					Value: "<",
					Pos:   i,
				})
				i++
			}

		case '>':
			if i+1 < len(input) && input[i+1] == '=' {
				tokens = append(tokens, Token{
					Type:  TokenGreaterEqual,
					Value: ">=",
					Pos:   i,
				})
				i += 2
			} else {
				tokens = append(tokens, Token{
					Type:  TokenGreater,
					Value: ">",
					Pos:   i,
				})
				i++
			}

		case '(':
			tokens = append(tokens, Token{
				Type:  TokenLParen,
				Value: "(",
				Pos:   i,
			})
			i++

		case ')':
			tokens = append(tokens, Token{
				Type:  TokenRParen,
				Value: ")",
				Pos:   i,
			})
			i++
		}
	}

	tokens = append(tokens, Token{
		Type: TokenEOF,
		Pos:  len(input),
	})
	return tokens, nil
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		ch == '_'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}
