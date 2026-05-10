package tokenizer

import (
	"strings"
	"unicode"
)

var RedirectOperators = []string{
	"1>>",
	"2>>",
	"1>",
	">>",
	"2>",
	">",
}

var AvailableOperators = []string{
	"1>>",
	"2>>",
	"1>",
	">>",
	"2>",
	">",
}

type TokenType int

const (
	WORD TokenType = iota
	OPERATOR
)

type Token struct {
	Type    TokenType
	Literal string
}

func Tokenize(cmd string) []Token {
	var tokens []Token

	for i := 0; i < len(cmd); {
		// Skip whitespace
		if unicode.IsSpace(rune(cmd[i])) {
			i++
			continue
		}

		// Operators first
		if op, ok := matchOperator(cmd[i:]); ok {
			tokens = append(tokens, Token{
				Type:    OPERATOR,
				Literal: op,
			})
			i += len(op)
			continue
		}

		// Parse a word
		var sb strings.Builder
		inSingleQuote := false
		inDoubleQuote := false

		for i < len(cmd) {
			ch := cmd[i]

			// Stop on whitespace outside quotes
			if unicode.IsSpace(rune(ch)) && !inSingleQuote && !inDoubleQuote {
				break
			}

			// Stop on operator outside quotes
			if !inSingleQuote && !inDoubleQuote {
				if _, ok := matchOperator(cmd[i:]); ok {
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
				// Escape the next char outside single quotes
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

		tokens = append(tokens, Token{
			Type:    WORD,
			Literal: sb.String(),
		})
	}

	return tokens
}

func matchOperator(s string) (string, bool) {
	for _, op := range AvailableOperators {
		if strings.HasPrefix(s, op) {
			return op, true
		}
	}
	return "", false
}