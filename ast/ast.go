package ast

import "chelang/token"

type Node interface {
	TokenLiteral() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

// Program is the root node of our AST
type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

// MostraStatement represents a `mostra` instruction
type MostraStatement struct {
	Token token.Token // The 'mostra' token
	Value Expression  // Default to a simple expression for now
}

func (ps *MostraStatement) statementNode()       {}
func (ps *MostraStatement) TokenLiteral() string { return ps.Token.Literal }

// CheStatement represents a variable declaration: `che <ident> = <expression>`
type CheStatement struct {
	Token token.Token // The 'che' token
	Name  *Identifier
	Value Expression
}

func (cs *CheStatement) statementNode()       {}
func (cs *CheStatement) TokenLiteral() string { return cs.Token.Literal }

// Identifier represents a variable name usage
type Identifier struct {
	Token token.Token // The IDENT token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }

// StringLiteral represents a string value
type StringLiteral struct {
	Token token.Token // The string token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }

// IntegerLiteral represents an integer value
type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
