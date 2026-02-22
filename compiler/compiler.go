package compiler

import (
	"chelang/ast"
	"fmt"
	"strings"
)

type Compiler struct {
	instructions []string
	stringsData  map[string]string // to store string literals in .data
	stringCount  int
	variables    map[string]bool // names of variables declared for .bss
}

func New() *Compiler {
	return &Compiler{
		instructions: []string{},
		stringsData:  make(map[string]string),
		stringCount:  0,
		variables:    make(map[string]bool),
	}
}

func (c *Compiler) Compile(node ast.Node) error {
	switch node := node.(type) {
	case *ast.Program:
		for _, s := range node.Statements {
			err := c.Compile(s)
			if err != nil {
				return err
			}
		}
	case *ast.CheStatement:
		// 1. Compile the value (it should end up in RAX or similar)
		err := c.compileExpression(node.Value)
		if err != nil {
			return err
		}
		// 2. Save it to memory
		c.variables[node.Name.Value] = true
		c.emit(fmt.Sprintf("    mov [rip + %s], rax", node.Name.Value))

	case *ast.MostraStatement:
		switch val := node.Value.(type) {
		case *ast.StringLiteral:
			label, strLen := c.addString(val.Value)
			c.emit("    # mostra string")
			c.emit("    mov rax, 1")                              // sys_write
			c.emit("    mov rdi, 1")                              // stdout
			c.emit(fmt.Sprintf("    lea rsi, [rip + %s]", label)) // pointer to string
			c.emit(fmt.Sprintf("    mov rdx, %d", strLen))        // length
			c.emit("    syscall")
		default:
			err := c.compileExpression(val)
			if err != nil {
				return err
			}
			c.emit("    # mostra expression (int)")
			c.emit("    call print_int")
		}
	}
	return nil
}

func (c *Compiler) compileExpression(expr ast.Expression) error {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		c.emit(fmt.Sprintf("    mov rax, %d", e.Value))
	case *ast.Identifier:
		if !c.variables[e.Value] {
			return fmt.Errorf("variable '%s' no declarada", e.Value)
		}
		c.emit(fmt.Sprintf("    mov rax, [rip + %s]", e.Value))
	default:
		return fmt.Errorf("expresión no soportada: %T", expr)
	}
	return nil
}

func (c *Compiler) addString(value string) (string, int) {
	label := fmt.Sprintf("str_%d", c.stringCount)
	c.stringCount++
	// append newline explicitly
	finalString := value + "\n"
	c.stringsData[label] = finalString
	return label, len(finalString)
}

func (c *Compiler) emit(instruction string) {
	c.instructions = append(c.instructions, instruction)
}

func (c *Compiler) Generate() string {
	var out strings.Builder

	// intel syntax representation
	out.WriteString(".intel_syntax noprefix\n")

	out.WriteString(".data\n")
	for label, val := range c.stringsData {
		escaped := strings.ReplaceAll(val, "\n", "\\n")
		out.WriteString(fmt.Sprintf("    %s: .ascii \"%s\"\n", label, escaped))
	}

	out.WriteString("\n.bss\n")
	for varName := range c.variables {
		out.WriteString(fmt.Sprintf("    %s: .quad 0\n", varName))
	}

	out.WriteString("\n.text\n")
	out.WriteString(".global _start\n")
	out.WriteString("_start:\n")

	for _, ins := range c.instructions {
		out.WriteString(ins + "\n")
	}

	out.WriteString("    # exit\n")
	out.WriteString("    mov rax, 60\n") // sys_exit
	out.WriteString("    mov rdi, 0\n")  // exit code 0
	out.WriteString("    syscall\n")

	// Helper for printing integers
	out.WriteString("\n# print_int routine\n")
	out.WriteString("print_int:\n")
	out.WriteString("    push rbp\n")
	out.WriteString("    mov rbp, rsp\n")
	out.WriteString("    sub rsp, 32\n")
	out.WriteString("    mov rcx, 10\n")
	out.WriteString("    lea rsi, [rbp - 1]\n")
	out.WriteString("    mov byte ptr [rsi], 10 # newline\n")
	out.WriteString("    mov rdx, 1\n")
	out.WriteString("pi_loop:\n")
	out.WriteString("    xor rdx, rdx\n")
	out.WriteString("    div rcx\n")
	out.WriteString("    add dl, '0'\n")
	out.WriteString("    dec rsi\n")
	out.WriteString("    mov [rsi], dl\n")
	out.WriteString("    inc rdx\n")
	out.WriteString("    test rax, rax\n")
	out.WriteString("    jnz pi_loop\n")
	out.WriteString("    \n")
	out.WriteString("    # sys_write\n")
	out.WriteString("    mov rax, 1\n")
	out.WriteString("    mov rdi, 1\n")
	out.WriteString("    # rsi points to the start of the string, rdx has the length\n")
	out.WriteString("    syscall\n")
	out.WriteString("    leave\n")
	out.WriteString("    ret\n")

	return out.String()
}
