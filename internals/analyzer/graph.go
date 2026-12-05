package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"github.com/Davethompson01/grato.git/internals/models"
	"golang.org/x/tools/go/packages"
)

func buildNodes(pkgs []*packages.Package) []models.Node {
	nodes := []models.Node{}

	for _, pkg := range pkgs {
		if pkg == nil {
			continue
		}

		for _, file := range pkg.Syntax {
			filename := pkg.Fset.Position(file.Pos()).Filename

			for _, declaration := range file.Decls {
				switch node := declaration.(type) {

				case *ast.FuncDecl:
					kind := "function"

					if node.Recv != nil {
						kind = "method"
					}

					nodes = append(nodes, models.Node{
						ID:       fmt.Sprintf("%s:%d", pkg.PkgPath, node.Name.Pos()),
						Name:     node.Name.Name,
						Kind:     kind,
						File:     filename,
						Package:  pkg.PkgPath,
						Position: pkg.Fset.Position(node.Name.Pos()).String(),
						Type:     objectType(pkg.TypesInfo, node.Name),
						Receiver: methodReceiver(node),
					})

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

							nodes = append(nodes, models.Node{
								ID:       fmt.Sprintf("%s:%d", pkg.PkgPath, item.Pos()),
								Name:     item.Name.Name,
								Kind:     kind,
								File:     filename,
								Package:  pkg.PkgPath,
								Position: pkg.Fset.Position(item.Pos()).String(),
								Type:     objectType(pkg.TypesInfo, item.Name),
							})

						case *ast.ValueSpec:
							kind := "variable"

							if node.Tok == token.CONST {
								kind = "constant"
							}

							for _, name := range item.Names {
								nodes = append(nodes, models.Node{
									ID:       fmt.Sprintf("%s:%d", pkg.PkgPath, name.Pos()),
									Name:     name.Name,
									Kind:     kind,
									File:     filename,
									Package:  pkg.PkgPath,
									Position: pkg.Fset.Position(name.Pos()).String(),
									Type:     objectType(pkg.TypesInfo, name),
								})
							}
						}
					}
				}
			}
		}
	}

	return nodes
}

// Keep type extraction centralized.
func objectType(info *types.Info, name *ast.Ident) string {
	if info == nil {
		return ""
	}

	object := info.Defs[name]
	if object == nil {
		return ""
	}

	return types.TypeString(object.Type(), func(p *types.Package) string {
		return p.Path()
	})
}

func buildCallEdges(
	pkgs []*packages.Package,
	nodes []models.Node,
) []models.Edge {

	edges := []models.Edge{}

	// Keep track of nodes that exist in our graph.
	nodeIDs := make(map[string]bool)

	for _, node := range nodes {
		nodeIDs[node.ID] = true
	}

	// Prevent duplicate edges.
	seen := make(map[string]bool)

	for _, pkg := range pkgs {

		if pkg.TypesInfo == nil {
			continue
		}

		for _, file := range pkg.Syntax {

			for _, declaration := range file.Decls {

				fn, ok := declaration.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}

				// Identify the caller.
				from := fmt.Sprintf(
					"%s:%d",
					pkg.PkgPath,
					fn.Name.Pos(),
				)

				if !nodeIDs[from] {
					continue
				}

				// Inspect the function body.
				ast.Inspect(fn.Body, func(n ast.Node) bool {

					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}

					// Resolve the called function.
					target := calledFunction(
						call.Fun,
						pkg.TypesInfo,
					)

					if target == nil || target.Pkg() == nil {
						return true
					}

					to := fmt.Sprintf(
						"%s:%d",
						target.Pkg().Path(),
						target.Pos(),
					)

					// Only connect nodes inside our graph.
					if !nodeIDs[to] {
						return true
					}

					edgeID := fmt.Sprintf(
						"%s->%s:calls",
						from,
						to,
					)

					if seen[edgeID] {
						return true
					}

					seen[edgeID] = true

					edges = append(edges, models.Edge{
						ID:   edgeID,
						From: from,
						To:   to,
						Kind: "calls",
					})

					return true
				})
			}
		}
	}

	return edges
}

// Resolve a function from a call expression.
func calledFunction(
	expr ast.Expr,
	info *types.Info,
) *types.Func {

	switch node := expr.(type) {

	case *ast.Ident:

		fn, _ := info.Uses[node].(*types.Func)
		return fn

	case *ast.SelectorExpr:

		// Method selection: user.Save()
		if selection := info.Selections[node]; selection != nil {
			fn, _ := selection.Obj().(*types.Func)
			return fn
		}

		// Package selection: repository.Save()
		fn, _ := info.Uses[node.Sel].(*types.Func)
		return fn

	case *ast.IndexExpr:

		// Generic function: Process[User]()
		return calledFunction(node.X, info)

	case *ast.IndexListExpr:

		// Generic function with multiple type parameters.
		return calledFunction(node.X, info)
	}

	return nil
}

func buildImportEdges(
	pkgs []*packages.Package,
) []models.Edge {

	edges := []models.Edge{}

	// Track packages that belong to the analyzed repository.
	knownPackages := make(map[string]bool)

	for _, pkg := range pkgs {
		knownPackages[pkg.PkgPath] = true
	}

	seen := make(map[string]bool)

	for _, pkg := range pkgs {

		// Source package node.
		from := "package:" + pkg.PkgPath

		for importPath, importedPkg := range pkg.Imports {

			if importedPkg == nil {
				continue
			}

			// Only include packages in our analyzed repository.
			if !knownPackages[importPath] {
				continue
			}

			to := "package:" + importPath

			edgeID := from + "->" + to + ":imports"

			if seen[edgeID] {
				continue
			}

			seen[edgeID] = true

			edges = append(edges, models.Edge{
				ID:   edgeID,
				From: from,
				To:   to,
				Kind: "imports",
			})
		}
	}

	return edges
}

func buildTypeEdges(
	pkgs []*packages.Package,
	nodes []models.Node,
) []models.Edge {

	edges := []models.Edge{}

	nodeIDs := make(map[string]bool)

	for _, node := range nodes {
		nodeIDs[node.ID] = true
	}

	seen := make(map[string]bool)

	for _, pkg := range pkgs {

		if pkg.TypesInfo == nil {
			continue
		}

		for _, file := range pkg.Syntax {

			for _, declaration := range file.Decls {

				fn, ok := declaration.(*ast.FuncDecl)

				if !ok || fn.Body == nil {
					continue
				}

				from := fmt.Sprintf(
					"%s:%d",
					pkg.PkgPath,
					fn.Name.Pos(),
				)

				if !nodeIDs[from] {
					continue
				}

				// Inspect every identifier inside the function.
				ast.Inspect(fn, func(n ast.Node) bool {

					ident, ok := n.(*ast.Ident)

					if !ok {
						return true
					}

					// Find the object referenced by this identifier.
					object := pkg.TypesInfo.Uses[ident]

					if object == nil {
						return true
					}

					// We only want type references.
					typeName, ok := object.(*types.TypeName)

					if !ok {
						return true
					}

					targetPkg := typeName.Pkg()

					if targetPkg == nil {
						return true
					}

					to := fmt.Sprintf(
						"%s:%d",
						targetPkg.Path(),
						typeName.Pos(),
					)

					if !nodeIDs[to] {
						return true
					}

					edgeID := fmt.Sprintf(
						"%s->%s:uses",
						from,
						to,
					)

					if seen[edgeID] {
						return true
					}

					seen[edgeID] = true

					edges = append(edges, models.Edge{
						ID:   edgeID,
						From: from,
						To:   to,
						Kind: "uses",
					})

					return true
				})
			}
		}
	}

	return edges
}

func methodReceiver(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}

	return exprName(fn.Recv.List[0].Type)
}

func exprName(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.Ident:
		return value.Name
	case *ast.StarExpr:
		return exprName(value.X)
	case *ast.IndexExpr:
		return exprName(value.X)
	case *ast.IndexListExpr:
		return exprName(value.X)
	case *ast.SelectorExpr:
		return exprName(value.X) + "." + value.Sel.Name
	default:
		return ""
	}
}
