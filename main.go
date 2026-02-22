package main

import (
	"chelang/compiler"
	"chelang/lexer"
	"chelang/parser"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <file.che>")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	inputBytes, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	l := lexer.New(string(inputBytes))
	p := parser.New(l)
	program := p.ParseProgram()

	if len(p.Errors()) != 0 {
		fmt.Println("Syntax errors:")
		for _, msg := range p.Errors() {
			fmt.Printf("\t%s\n", msg)
		}
		os.Exit(1)
	}

	c := compiler.New()
	err = c.Compile(program)
	if err != nil {
		fmt.Printf("Compilation error: %v\n", err)
		os.Exit(1)
	}

	asm := c.Generate()

	asmFile := "output.s"
	err = os.WriteFile(asmFile, []byte(asm), 0644)
	if err != nil {
		fmt.Printf("Error writing assembly: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Generating assembly... [output.s]")

	// Assemble using GNU Assembler
	cmdAs := exec.Command("as", asmFile, "-o", "output.o")
	if out, err := cmdAs.CombinedOutput(); err != nil {
		fmt.Printf("Assembler error: %v\nOutput: %s\n", err, out)
		os.Exit(1)
	}

	fmt.Println("Linking object file... [output.o -> program]")

	// Link using GNU Linker
	cmdLd := exec.Command("ld", "output.o", "-o", "program")
	if out, err := cmdLd.CombinedOutput(); err != nil {
		fmt.Printf("Linker error: %v\nOutput: %s\n", err, out)
		os.Exit(1)
	}

	fmt.Println("Success! Executable ready: ./program")
}
