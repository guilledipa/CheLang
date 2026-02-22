package lexer

import (
	"chelang/token"
	"testing"
)

func TestNextToken(t *testing.T) {
	input := `mostra "hola mundo!"
mostra "este es nuestro compilador, che"
che golazos = 10`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.MOSTRA, "mostra"},
		{token.STRING, "hola mundo!"},
		{token.MOSTRA, "mostra"},
		{token.STRING, "este es nuestro compilador, che"},
		{token.CHE, "che"},
		{token.IDENT, "golazos"},
		{token.ASSIGN, "="},
		{token.INT, "10"},
		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}
