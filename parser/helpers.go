package parser

import (
	"fmt"
	"github.com/ImperishableMe/Moneky/token"
)

func (p *Parser) curTokenIs(tokType token.TokenType) bool {
	return p.curToken.Type == tokType
}

// Peeks

func (p *Parser) peekTokenIs(tokType token.TokenType) bool {
	return p.peekToken.Type == tokType
}

func (p *Parser) expectPeek(tokType token.TokenType) bool {
	if p.peekTokenIs(tokType) {
		p.nextToken()
		return true
	}
	p.peekError(tokType)
	return false
}

func (p *Parser) expectCurrent(tokType token.TokenType) bool {
	if !p.curTokenIs(tokType) {
		msg := fmt.Sprintf("expected cur token to be %s, got %s", tokType, p.curToken.Type)
		p.errors = append(p.errors, msg)
		return false
	}
	p.nextToken()
	return true
}

func (p *Parser) peekError(t token.TokenType) {
	msg := fmt.Sprintf("expected next token to be %s, got %s instead", t, p.peekToken.Type)
	p.errors = append(p.errors, msg)
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) registerPrefixFn(tokenType token.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfixFn(tokenType token.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func (p *Parser) noPrefixParseFnError(t token.TokenType) {
	msg := fmt.Sprintf("no prefix parse function for %s found", t)
	p.errors = append(p.errors, msg)
}
