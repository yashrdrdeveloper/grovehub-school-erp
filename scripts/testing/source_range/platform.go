// platform-source-range prints the source ranges of named top-level Go functions.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

type lineRange [2]int

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: platform-source-range <file>=<function> [<file>=<function> ...]")
		os.Exit(2)
	}

	ranges := make(map[string]lineRange, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		path, name, ok := strings.Cut(arg, "=")
		if !ok || path == "" || name == "" {
			fmt.Fprintf(os.Stderr, "invalid function range argument %q; expected <file>=<function>\n", arg)
			os.Exit(2)
		}
		rangeInFile, err := functionRange(path, name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		ranges[path] = rangeInFile
	}
	if err := json.NewEncoder(os.Stdout).Encode(ranges); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func functionRange(path, name string) (lineRange, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, path, nil, parser.AllErrors|parser.ParseComments)
	if err != nil {
		return lineRange{}, fmt.Errorf("parse %s: %w", path, err)
	}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || function.Name.Name != name {
			continue
		}
		return lineRange{
			set.Position(function.Pos()).Line,
			set.Position(function.End()).Line,
		}, nil
	}
	return lineRange{}, fmt.Errorf("%s: top-level function %s not found", path, name)
}
