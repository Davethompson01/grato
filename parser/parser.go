package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
)

type ParsedFile struct {
	Path string
	AST  *ast.File
}

type Result struct {
	Files       []*ParsedFile `json:"-"`
	Parsed      int           `json:"parsed"`
	Failed      int           `json:"failed"`
	ParseErrors []string      `json:"parse_errors"`
}

func Parse(files []string) (*Result, error) {
	fset := token.NewFileSet()

	result := &Result{
		Files:       []*ParsedFile{},
		ParseErrors: []string{},
	}

	for _, path := range files {
		file, err := parser.ParseFile(
			fset,
			path,
			nil,
			parser.ParseComments|parser.AllErrors,
		)

		if err != nil {
			result.Failed++
			result.ParseErrors = append(
				result.ParseErrors,
				err.Error(),
			)
			continue
		}

		result.Files = append(result.Files, &ParsedFile{
			Path: path,
			AST:  file,
		})

		result.Parsed++
	}

	return result, nil
}
