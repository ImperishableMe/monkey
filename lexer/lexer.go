package lexer

import (
	"github.com/ImperishableMe/Moneky/token"
)

// TODO:
// 1. Fix the token emitting system. We only need
// the TOKEN type from the switch case, not token Literal.
// The Literal portion can be calculated from [start, cur)

type Lexer struct {
	// the invariant we want to maintain is that
	// after every call to the NextToken,
	// we will have [start, current) containing the current
	// token.

	input   string
	start   int  // current position in input (points to current char)
	current int  // current reading position in input (after current char). It is needed to peek ahead of the stream to decide on the current token.
	ch      byte // current character under scrutiny
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.current >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.current]
	}
	l.start = l.current
	l.current++
}

func (l *Lexer) peekChar() byte {
	if l.current >= len(l.input) {
		return 0
	} else {
		return l.input[l.current]
	}
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token
	l.eatUpWhiteSpace()

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{
				Type:    token.EQ,
				Literal: string(ch) + string(l.ch),
			}
		} else {
			tok = newToken(token.ASSIGN, l.ch)
		}
	case ';':
		tok = newToken(token.SEMICOLON, l.ch)
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case ':':
		tok = newToken(token.COLON, l.ch)

	case '(':
		tok = newToken(token.LPAREN, l.ch)
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case '{':
		tok = newToken(token.LBRACE, l.ch)
	case '}':
		tok = newToken(token.RBRACE, l.ch)
	case '[':
		tok = newToken(token.LBRACKET, l.ch)
	case ']':
		tok = newToken(token.RBRACKET, l.ch)

	case '+':
		tok = newToken(token.PLUS, l.ch)
	case '-':
		tok = newToken(token.MINUS, l.ch)
	case '*':
		tok = newToken(token.ASTERISK, l.ch)
	case '/':
		tok = newToken(token.SLASH, l.ch)

	case '<':
		tok = newToken(token.LT, l.ch)
	case '>':
		tok = newToken(token.GT, l.ch)

	case '"':
		tok.Type = token.STRING
		tok.Literal = l.readString()

	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{
				Type:    token.NOT_EQ,
				Literal: string(ch) + string(l.ch),
			}
		} else {
			tok = newToken(token.BANG, l.ch)
		}
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if isLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.TypeFromIdentifier(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Type = token.INT
			tok.Literal = l.readNumber()
			return tok
		} else {
			tok = newToken(token.ILLEGAL, l.ch)
		}
	}
	l.readChar()
	return tok
}

func (l *Lexer) readIdentifier() string {
	position := l.start
	for isLetter(l.ch) {
		l.readChar()
	}
	return l.input[position:l.start]
}

func (l *Lexer) readNumber() string {
	pos := l.start
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[pos:l.start]
}

func (l *Lexer) readString() string {
	pos := l.start + 1
	for {
		l.readChar()
		if l.ch == '"' || l.ch == 0 {
			break
		}
	}
	return l.input[pos:l.start]
}

func (l *Lexer) eatUpWhiteSpace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func newToken(tokenType token.TokenType, ch byte) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch)}
}
