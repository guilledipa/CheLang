package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENT  = "IDENT" // any variable name
	STRING = "STRING"
	INT    = "INT"

	// Operators
	ASSIGN = "="

	// Keywords
	MOSTRA = "MOSTRA"
	CHE    = "CHE"
)

var keywords = map[string]TokenType{
	"mostra": MOSTRA,
	"che":    CHE,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
