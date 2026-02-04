package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wilberton/vort/pkg/checker"
	"github.com/wilberton/vort/pkg/emitter"
	"github.com/wilberton/vort/pkg/lexer"
	"github.com/wilberton/vort/pkg/parser"
)

func main() {
	minify := flag.Bool("minify", false, "Emit minified JavaScript")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("Usage: vort [--minify] <file.ts|dir>")
		os.Exit(1)
	}

	path := flag.Arg(0)
	info, err := os.Stat(path)
	if err != nil {
		fmt.Printf("Error accessing path: %v\n", err)
		os.Exit(1)
	}

	files := []string{}
	if info.IsDir() {
		err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && strings.HasSuffix(p, ".ts") {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			fmt.Printf("Error walking directory: %v\n", err)
			os.Exit(1)
		}
	} else {
		if strings.HasSuffix(path, ".ts") {
			files = append(files, path)
		} else {
			fmt.Println("Error: input file must be a .ts file")
			os.Exit(1)
		}
	}

	hasErrors := false
	for _, file := range files {
		if !processFile(file, *minify) {
			hasErrors = true
		}
	}

	if hasErrors {
		os.Exit(1)
	}
}

func processFile(filename string, minify bool) bool {
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", filename, err)
		return false
	}

	source := string(content)
	lines := strings.Split(source, "\n")

	l := lexer.New(source)
	p := parser.New(l, filename)
	program := p.ParseProgram()

	if len(p.Errors) > 0 {
		fmt.Printf("\nSyntax Errors in %s:\n", filename)
		for _, err := range p.Errors {
			fmt.Printf("- %s\n", err)
		}
		return false
	}

	c := checker.New()
	c.Check(program)

	if len(c.Errors) > 0 {
		fmt.Printf("\nType Errors in %s:\n", filename)
		for _, err := range c.Errors {
			fmt.Printf("%s[%d:%d] %s\n", err.File, err.Line, err.Col, err.Msg)
			if err.Line > 0 && err.Line <= len(lines) {
				fmt.Printf("  %d | %s\n", err.Line, lines[err.Line-1])
				padding := ""
				if err.Col > 0 {
					padding = strings.Repeat(" ", err.Col-1)
				}
				fmt.Printf("    | %s^\n", padding)
			}
		}
		return false
	}

	e := emitter.New()
	output := e.Emit(program)

	if minify {
		minified := emitter.Minify(output)
		ratio := 0.0
		if len(output) > 0 {
			ratio = 100.0 * float64(len(minified)) / float64(len(output))
		}
		fmt.Fprintf(os.Stderr, "[minify] %s: %dB -> %dB (%.2f%%)\n", filename, len(output), len(minified), ratio)
		output = minified
	}

	fmt.Println(output)
	return true
}
