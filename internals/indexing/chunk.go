package indexing

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type Options struct {
	IncludeTests bool
}

type Chunker struct {
	root    string
	options Options
	fset    *token.FileSet
}

func NewChunker(root string, options Options) (*Chunker, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve repository path: %w", err)
	}

	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("inspect repository: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("repository path is not a directory")
	}

	return &Chunker{
		root:    absRoot,
		options: options,
		fset:    token.NewFileSet(),
	}, nil
}

func ChunkRepository(
	ctx context.Context,
	root string,
	options Options,
) ([]CodeDocument, error) {
	chunker, err := NewChunker(root, options)
	if err != nil {
		return nil, err
	}

	return chunker.Chunk(ctx)
}

func (c *Chunker) Chunk(ctx context.Context) ([]CodeDocument, error) {
	var documents []CodeDocument

	err := filepath.WalkDir(c.root, func(
		path string,
		entry os.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		if entry.IsDir() {
			if path != c.root && shouldSkipDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		if filepath.Ext(path) != ".go" {
			return nil
		}

		if !c.options.IncludeTests &&
			strings.HasSuffix(path, "_test.go") {
			return nil
		}

		chunks, err := c.chunkFile(path)
		if err != nil {
			return fmt.Errorf("chunk %s: %w", path, err)
		}

		documents = append(documents, chunks...)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walk repository: %w", err)
	}

	return documents, nil
}

func shouldSkipDirectory(name string) bool {
	switch name {
	case ".git",
		"vendor",
		"node_modules",
		".venv",
		"venv",
		"dist",
		"build":
		return true
	}

	return strings.HasPrefix(name, ".")
}

func (c *Chunker) chunkFile(path string) ([]CodeDocument, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	file, err := parser.ParseFile(
		c.fset,
		path,
		source,
		parser.ParseComments|parser.AllErrors,
	)
	if err != nil {
		return nil, err
	}

	relativePath, err := filepath.Rel(c.root, path)
	if err != nil {
		return nil, err
	}

	relativePath = filepath.ToSlash(relativePath)

	var documents []CodeDocument

	for _, declaration := range file.Decls {
		switch decl := declaration.(type) {
		case *ast.FuncDecl:
			document, err := c.chunkFunction(
				source,
				file.Name.Name,
				relativePath,
				decl,
			)
			if err != nil {
				return nil, err
			}

			documents = append(documents, document)

		case *ast.GenDecl:
			chunks, err := c.chunkGeneralDeclaration(
				source,
				file.Name.Name,
				relativePath,
				decl,
			)
			if err != nil {
				return nil, err
			}

			documents = append(documents, chunks...)
		}
	}

	return documents, nil
}

func (c *Chunker) chunkFunction(
	source []byte,
	packageName string,
	filePath string,
	decl *ast.FuncDecl,
) (CodeDocument, error) {
	symbol := decl.Name.Name
	kind := "function"

	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		kind = "method"

		receiver := receiverName(decl.Recv.List[0].Type)
		if receiver != "" {
			symbol = receiver + "." + symbol
		}
	}

	start := decl.Pos()
	if decl.Doc != nil {
		start = decl.Doc.Pos()
	}

	return c.makeDocument(
		source,
		packageName,
		filePath,
		symbol,
		kind,
		start,
		decl.End(),
	)
}

func (c *Chunker) chunkGeneralDeclaration(
	source []byte,
	packageName string,
	filePath string,
	decl *ast.GenDecl,
) ([]CodeDocument, error) {
	var documents []CodeDocument

	for _, spec := range decl.Specs {
		var (
			symbol string
			kind   string
			start  token.Pos
			end    token.Pos
		)

		switch item := spec.(type) {
		case *ast.TypeSpec:
			symbol = item.Name.Name
			kind = typeKind(item)

			start = item.Pos()
			if item.Doc != nil {
				start = item.Doc.Pos()
			} else if decl.Doc != nil {
				start = decl.Doc.Pos()
			}

			end = item.End()

		case *ast.ValueSpec:
			if decl.Tok != token.CONST && decl.Tok != token.VAR {
				continue
			}

			kind = strings.ToLower(decl.Tok.String())
			start = item.Pos()

			if item.Doc != nil {
				start = item.Doc.Pos()
			} else if decl.Doc != nil {
				start = decl.Doc.Pos()
			}

			end = item.End()

			names := make([]string, 0, len(item.Names))
			for _, name := range item.Names {
				names = append(names, name.Name)
			}
			symbol = strings.Join(names, ", ")

		default:
			continue
		}

		document, err := c.makeDocument(
			source,
			packageName,
			filePath,
			symbol,
			kind,
			start,
			end,
		)
		if err != nil {
			return nil, err
		}

		documents = append(documents, document)
	}

	return documents, nil
}

func (c *Chunker) makeDocument(
	source []byte,
	packageName string,
	filePath string,
	symbol string,
	kind string,
	start token.Pos,
	end token.Pos,
) (CodeDocument, error) {
	startPosition := c.fset.Position(start)
	endPosition := c.fset.Position(end)

	if startPosition.Offset < 0 ||
		endPosition.Offset > len(source) ||
		startPosition.Offset >= endPosition.Offset {
		return CodeDocument{}, fmt.Errorf(
			"invalid source range for %s",
			symbol,
		)
	}

	content := strings.TrimSpace(string(
		source[startPosition.Offset:endPosition.Offset],
	))

	if content == "" {
		return CodeDocument{}, fmt.Errorf(
			"empty source content for %s",
			symbol,
		)
	}

	symbol = normalizeSymbol(symbol)

	return CodeDocument{
		ID:          newDocumentID(filePath, kind, symbol, content),
		Symbol:      symbol,
		Kind:        kind,
		Package:     packageName,
		FilePath:    filePath,
		StartLine:   startPosition.Line,
		EndLine:     endPosition.Line,
		Content:     content,
		ContentHash: newContentHash(content),
	}, nil
}

func typeKind(spec *ast.TypeSpec) string {
	switch spec.Type.(type) {
	case *ast.InterfaceType:
		return "interface"
	case *ast.StructType:
		return "struct"
	default:
		return "type"
	}
}

func receiverName(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.Ident:
		return value.Name

	case *ast.StarExpr:
		return receiverName(value.X)

	case *ast.IndexExpr:
		return receiverName(value.X)

	case *ast.IndexListExpr:
		return receiverName(value.X)

	case *ast.SelectorExpr:
		return receiverName(value.X) + "." + value.Sel.Name
	}

	return ""
}
