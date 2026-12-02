package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"

	"golang.org/x/tools/go/packages"
)

type Declaration struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Position string `json:"position"`
	Type     string `json:"type,omitempty"`
}

type PackageResult struct {
	Name         string        `json:"name"`
	ImportPath   string        `json:"import_path"`
	Directory    string        `json:"directory"`
	Imports      []string      `json:"imports"`
	Declarations []Declaration `json:"declarations"`
	TypeErrors   []string      `json:"type_errors"`
}

type Result struct {
	Packages []PackageResult `json:"packages"`
}

func Analyze(root string) (*Result, error) {
	cfg := &packages.Config{
		Dir: root,
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedSyntax |
			packages.NeedTypes |
			packages.NeedTypesInfo |
			packages.NeedImports |
			packages.NeedDeps |
			packages.NeedModule,
	}

	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, fmt.Errorf("package loading failed: %w", err)
	}

	result := &Result{
		Packages: []PackageResult{},
	}

	for _, pkg := range pkgs {
		item := PackageResult{
			Name:         pkg.Name,
			ImportPath:   pkg.PkgPath,
			Imports:      []string{},
			Declarations: []Declaration{},
			TypeErrors:   []string{},
		}

		if len(pkg.GoFiles) > 0 {
			item.Directory = filepath.Dir(pkg.GoFiles[0])
		}

		for importPath := range pkg.Imports {
			item.Imports = append(item.Imports, importPath)
		}

		for _, packageError := range pkg.Errors {
			item.TypeErrors = append(
				item.TypeErrors,
				packageError.Error(),
			)
		}

		for _, file := range pkg.Syntax {
			extractDeclarations(
				pkg.Fset,
				file,
				pkg.TypesInfo,
				&item,
			)
		}

		result.Packages = append(result.Packages, item)
	}

	return result, nil
}

func extractDeclarations(
	fset *token.FileSet,
	file *ast.File,
	info *types.Info,
	result *PackageResult,
) {
	for _, declaration := range file.Decls {
		switch node := declaration.(type) {

		case *ast.FuncDecl:
			kind := "function"

			if node.Recv != nil {
				kind = "method"
			}

			result.Declarations = append(
				result.Declarations,
				Declaration{
					Name:     node.Name.Name,
					Kind:     kind,
					Position: fset.Position(node.Pos()).String(),
					Type:     objectType(info, node.Name),
				},
			)

		case *ast.GenDecl:
			for _, spec := range node.Specs {
				switch item := spec.(type) {

				case *ast.TypeSpec:
					kind := "type"

					switch item.Type.(type) {
					case *ast.StructType:
						kind = "struct"
					case *ast.InterfaceType:
						kind = "interface"
					}

					result.Declarations = append(
						result.Declarations,
						Declaration{
							Name:     item.Name.Name,
							Kind:     kind,
							Position: fset.Position(item.Pos()).String(),
							Type:     objectType(info, item.Name),
						},
					)

				case *ast.ValueSpec:
					kind := "variable"

					if node.Tok.String() == "const" {
						kind = "constant"
					}

					for _, name := range item.Names {
						result.Declarations = append(
							result.Declarations,
							Declaration{
								Name:     name.Name,
								Kind:     kind,
								Position: fset.Position(name.Pos()).String(),
								Type:     objectType(info, name),
							},
						)
					}
				}
			}
		}
	}
}

func objectType(info *types.Info, name *ast.Ident) string {
	if info == nil {
		return ""
	}

	object := info.Defs[name]
	if object == nil {
		return ""
	}

	return object.Type().String()
}
