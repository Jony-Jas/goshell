package tokenizer

import (
	"strings"
	"unicode"
)

type TokenType int

const (
	WORD TokenType = iota
	OPERATOR
	PIPE
)

type Token struct {
	Type    TokenType
	Literal string
}

var RedirectOperators = []string{
	"1>>",
	"2>>",
	"1>",
	">>",
	"2>",
	">",
}

func Tokenize(cmd string) []Token {
	var tokens []Token

	for i := 0; i < len(cmd); {
		if unicode.IsSpace(rune(cmd[i])) {
			i++
			continue
		}

		if cmd[i] == '|' {
			tokens = append(tokens, Token{Type: PIPE, Literal: "|"})
			i++
			continue
		}

		if op, ok := matchOperator(cmd[i:]); ok {
			tokens = append(tokens, Token{Type: OPERATOR, Literal: op})
			i += len(op)
			continue
		}

		var sb strings.Builder
		inSingleQuote := false
		inDoubleQuote := false

		for i < len(cmd) {
			ch := cmd[i]

			if unicode.IsSpace(rune(ch)) && !inSingleQuote && !inDoubleQuote {
				break
			}

			if !inSingleQuote && !inDoubleQuote {
				if _, ok := matchOperator(cmd[i:]); ok {
					break
				}
				if ch == '|' {
					break
				}
			}

			switch ch {
			case '\'':
				if !inDoubleQuote {
					inSingleQuote = !inSingleQuote
				} else {
					sb.WriteByte(ch)
				}

			case '"':
				if !inSingleQuote {
					inDoubleQuote = !inDoubleQuote
				} else {
					sb.WriteByte(ch)
				}

			case '\\':
				if !inSingleQuote && i+1 < len(cmd) {
					i++
					sb.WriteByte(cmd[i])
				} else {
					sb.WriteByte(ch)
				}

			default:
				sb.WriteByte(ch)
			}

			i++
		}

		tokens = append(tokens, Token{Type: WORD, Literal: sb.String()})
	}

	return tokens
}

func matchOperator(s string) (string, bool) {
	for _, op := range RedirectOperators {
		if strings.HasPrefix(s, op) {
			return op, true
		}
	}
	return "", false
}
