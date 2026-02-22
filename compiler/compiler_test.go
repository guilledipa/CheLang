package compiler

import (
	"chelang/lexer"
	"chelang/parser"
	"strings"
	"testing"
)

func TestCompiler(t *testing.T) {
	input := `
mostra "hola mundo!"
mostra "desde nuestro compilador, che"
`
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()

	if len(p.Errors()) != 0 {
		t.Fatalf("parser errors: %v", p.Errors())
	}

	c := New()
	err := c.Compile(program)
	if err != nil {
		t.Fatalf("compiler error: %s", err)
	}

	asm := c.Generate()

	if !strings.Contains(asm, "str_0: .ascii \"hola mundo!\\n\"") {
		t.Errorf("missing first string in asm:\n%s", asm)
	}
	if !strings.Contains(asm, "str_1: .ascii \"desde nuestro compilador, che\\n\"") {
		t.Errorf("missing second string in asm:\n%s", asm)
	}

	if !strings.Contains(asm, "lea rsi, [rip + str_0]") {
		t.Errorf("missing lea for str_0. asm:\n%s", asm)
	}

	if !strings.Contains(asm, "mov rax, 60") {
		t.Errorf("missing exit syscall. asm:\n%s", asm)
	}
}
