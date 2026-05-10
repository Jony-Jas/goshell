package parser

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/tokenizer"
)

type Parser struct {
	tokens []tokenizer.Token
	pos int
}

func New(tokens []tokenizer.Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos: 0,
	}
}

func (p *Parser) Parse() (Node, error) {
	cmd, err := p.parseCommand()

	if err != nil {
		return nil, err
	}

	if p.peekOperator(tokenizer.RedirectOperators...) {
		np, ok := p.next()

		if !ok {
			return nil, fmt.Errorf("error")
		}

		op := np.Literal

		if p.isAtEnd() {
			return nil, fmt.Errorf("expected file after %s", op)
		}

		fileTok, _ := p.next()
		if fileTok.Type != tokenizer.WORD {
			return nil, fmt.Errorf("expected filename after %s", op)
		}

		return &RedirectNode{
			Command:      cmd,
			Operator: op,
			File:     fileTok.Literal,
		}, nil
	}

	return cmd, nil
}

func (p *Parser) parseCommand() (*CommandNode, error) {
	var args []string

	for !p.isAtEnd() {
		tok, ok := p.peek()

		if !ok {
			return &CommandNode{}, fmt.Errorf("error parsing")
		}

		if tok.Type == tokenizer.OPERATOR {
			break
		}

		if tok.Type != tokenizer.WORD {
			return nil, fmt.Errorf("unexpected token: %s", tok.Literal)
		}
		
		args = append(args, tok.Literal)
		p.pos++;
	}

	if len(args) == 0 {
		return &CommandNode{}, fmt.Errorf("empty command")
	}

	return &CommandNode{Args: args}, nil
}

func (p *Parser) peekOperator(ops ...string) bool {
	if p.isAtEnd() {
		return false
	}

	tok, ok := p.peek()

	if !ok || tok.Type != tokenizer.OPERATOR {
		return false
	}

	for _, op := range(ops) {
		if tok.Literal == op {
			return  true
		}
	}	

	return false
}

func (p *Parser) isAtEnd() bool {
	return p.pos >= len(p.tokens)
}

func (p *Parser) peek() (tokenizer.Token, bool) {
	if p.isAtEnd() {
		return tokenizer.Token{}, false
	}

	return p.tokens[p.pos], true
}

func (p *Parser) next() (tokenizer.Token, bool) {
	if p.isAtEnd() {
		return tokenizer.Token{}, false
	}

	tok := p.tokens[p.pos]
	p.pos++

	return tok, true
}

