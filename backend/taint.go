package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func AnalyzeGoCode(filePath string) (string, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return "", err
	}

	var results string
	ast.Inspect(node, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		// Look for os/exec.Command calls
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == "exec" && sel.Sel.Name == "Command" {
				pos := fset.Position(n.Pos())
				results += fmt.Sprintf("Found sink: exec.Command at %s\n", pos.String())
				// Context extraction (simulated for now)
				results += fmt.Sprintf("Context: ... sh -c <user-input> ...\n")
			}
		}
		return true
	})

	return results, nil
}
