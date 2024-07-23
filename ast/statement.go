package ast

import (
	"github.com/ImperishableMe/Moneky/token"
	"strings"
)

type LetStatement struct {
	Token token.Token
	Name  *Identifier
	Value Expression
}

func (ls *LetStatement) statementNode()       {}
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }
func (ls *LetStatement) String() string {
	var out strings.Builder
	out.WriteString(ls.TokenLiteral() + " ")
	out.WriteString(ls.Name.String())
	out.WriteString(" = ")
	if ls.Value != nil {
		out.WriteString(ls.Value.String())
	}
	out.WriteString(";")
	return out.String()
}

type ReturnStatement struct {
	Token       token.Token
	ReturnValue Expression
}

func (rs *ReturnStatement) statementNode()       {}
func (rs *ReturnStatement) TokenLiteral() string { return rs.Token.Literal }
func (rs *ReturnStatement) String() string {
	var out strings.Builder
	out.WriteString(rs.TokenLiteral() + " ")
	if rs.ReturnValue != nil {
		out.WriteString(rs.ReturnValue.String())
	}
	out.WriteString(";")
	return out.String()
}

// ExpressionStatement is a wrapper around the Expression interface.
// Mostly because we are building an interpreter. And an interpreter
// should support inline expression evaluation. For example, you can write
//
//	```bash
//
// >> 2 + 2
//
//	```
//
// in a python REPL, and expect it to spit out `4`.
// In order to support that, we also need to consider a standalone expression
// as a statement.
type ExpressionStatement struct {
	Token      token.Token //
	Expression Expression
}

func (e *ExpressionStatement) TokenLiteral() string {
	return e.Token.Literal
}
func (e *ExpressionStatement) statementNode() {}
func (e *ExpressionStatement) String() string {
	if e.Expression != nil {
		return e.Expression.String()
	}
	return ""
}

type BlockStatement struct {
	Token      token.Token // the { token
	Statements []Statement
}

func (e *BlockStatement) TokenLiteral() string {
	return e.Token.Literal
}
func (e *BlockStatement) statementNode() {}
func (e *BlockStatement) String() string {
	var out strings.Builder
	out.WriteString("{")
	for _, s := range e.Statements {
		out.WriteString(s.String())
	}
	out.WriteString("}")
	return out.String()
}
