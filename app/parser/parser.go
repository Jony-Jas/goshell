package parser

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/tokenizer"
)

type Parser struct {
	tokens []tokenizer.Token
	pos    int
}

func New(tokens []tokenizer.Token) *Parser {
	return &Parser{tokens: tokens}
}

func (p *Parser) Parse() (Node, error) {
	if p.isAtEnd() {
		return nil, fmt.Errorf("empty command")
	}

	first, err := p.parseStage()
	if err != nil {
		return nil, err
	}

	stages := []Node{first}
	for p.peekPipe() {
		p.next() // consume |
		if p.isAtEnd() {
			return nil, fmt.Errorf("expected command after |")
		}

		next, err := p.parseStage()
		if err != nil {
			return nil, err
		}
		stages = append(stages, next)
	}

	if len(stages) == 1 {
		return stages[0], nil
	}

	return &PipelineNode{Node: stages}, nil
}

func (p *Parser) parseStage() (Node, error) {
	command, err := p.parseCommand()
	if err != nil {
		return nil, err
	}

	if !p.peekOperator(tokenizer.RedirectOperators...) {
		return command, nil
	}

	op, ok := p.next()
	if !ok {
		return nil, fmt.Errorf("error")
	}

	if p.isAtEnd() {
		return nil, fmt.Errorf("expected file after %s", op.Literal)
	}

	fileTok, ok := p.next()
	if !ok {
		return nil, fmt.Errorf("expected file after %s", op.Literal)
	}

	if fileTok.Type != tokenizer.WORD {
		return nil, fmt.Errorf("expected filename after %s", op.Literal)
	}

	return &RedirectNode{
		Command:  command,
		Operator: op.Literal,
		File:     fileTok.Literal,
	}, nil
}

func (p *Parser) parseCommand() (*CommandNode, error) {
	args := make([]string, 0, 4)

	for !p.isAtEnd() {
		tok, ok := p.peek()
		if !ok {
			break
		}

		if tok.Type == tokenizer.PIPE || tok.Type == tokenizer.OPERATOR {
			break
		}

		if tok.Type != tokenizer.WORD {
			return nil, fmt.Errorf("unexpected token: %s", tok.Literal)
		}

		args = append(args, tok.Literal)
		p.pos++
	}

	if len(args) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	return &CommandNode{Args: args}, nil
}

func (p *Parser) peekOperator(operators ...string) bool {
	if p.isAtEnd() {
		return false
	}

	tok, ok := p.peek()
	if !ok || tok.Type != tokenizer.OPERATOR {
		return false
	}

	for _, op := range operators {
		if tok.Literal == op {
			return true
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

func (p *Parser) peekPipe() bool {
	if p.isAtEnd() {
		return false
	}
	tok, ok := p.peek()
	return ok && tok.Type == tokenizer.PIPE
}
