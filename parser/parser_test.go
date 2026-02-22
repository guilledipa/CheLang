package parser

import (
	"chelang/ast"
	"chelang/lexer"
	"testing"
)

func TestMostraStatements(t *testing.T) {
	input := `
mostra "hola mundo!"
mostra "desde nuestro compilador, che"
`
	l := lexer.New(input)
	p := New(l)

	program := p.ParseProgram()
	checkParserErrors(t, p)

	if program == nil {
		t.Fatalf("ParseProgram() returned nil")
	}
	if len(program.Statements) != 2 {
		t.Fatalf("program.Statements does not contain 2 statements. got=%d", len(program.Statements))
	}

	tests := []struct {
		expectedString string
	}{
		{"hola mundo!"},
		{"desde nuestro compilador, che"},
	}

	for i, tt := range tests {
		stmt := program.Statements[i]

		mostraStmt, ok := stmt.(*ast.MostraStatement)
		if !ok {
			t.Errorf("s not *ast.MostraStatement. got=%T", stmt)
			continue
		}

		if mostraStmt.TokenLiteral() != "mostra" {
			t.Errorf("mostraStmt.TokenLiteral not 'mostra', got=%q", mostraStmt.TokenLiteral())
		}

		strLit, ok := mostraStmt.Value.(*ast.StringLiteral)
		if !ok {
			t.Errorf("mostraStmt.Value not *ast.StringLiteral. got=%T", mostraStmt.Value)
			continue
		}

		if strLit.Value != tt.expectedString {
			t.Errorf("strLit.Value not %s. got=%s", tt.expectedString, strLit.Value)
		}
	}
}

func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()
	if len(errors) == 0 {
		return
	}

	t.Errorf("parser has %d errors", len(errors))
	for _, msg := range errors {
		t.Errorf("parser error: %q", msg)
	}
	t.FailNow()
}
