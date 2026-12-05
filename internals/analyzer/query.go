package analyzer

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Davethompson01/grato.git/internals/models"
)

const graphScope = "In-repository functions, methods, named types, and package imports. Standard library and third-party calls are omitted."

const (
	defaultTraceLimit = 5
	maxTraceLimit     = 8
	maxCallers        = 20
	maxRelations      = 20
)

// Symbol is a graph node the agent can cite.
type Symbol struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Package  string `json:"package"`
	File     string `json:"file"`
	Position string `json:"position,omitempty"`
}

// CallerView is one caller and the in-repository dependencies of that caller.
type CallerView struct {
	Caller  Symbol   `json:"caller"`
	Calls   []Symbol `json:"calls"`
	Uses    []Symbol `json:"uses"`
	Imports []string `json:"imports"`
}

// SymbolTrace answers who calls one symbol and what each caller depends on.
type SymbolTrace struct {
	Symbol  Symbol       `json:"symbol"`
	Callers []CallerView `json:"callers"`
}

// TraceQuery selects functions and methods to trace.
type TraceQuery struct {
	Symbol  string
	Package string
	File    string
	Limit   int
}

// TraceResult is the evidence returned to the agent.
type TraceResult struct {
	Matches []SymbolTrace `json:"matches"`
	Scope   string        `json:"scope"`
	Note    string        `json:"note,omitempty"`
}

// Graph indexes call, type-use, and import edges for lookup.
type Graph struct {
	nodes     map[string]models.Node
	callersOf map[string][]string
	callsFrom map[string][]string
	usesFrom  map[string][]string
	importsOf map[string][]string
	functions []models.Node
}

func NewGraph(result *Result) (*Graph, error) {
	if result == nil {
		return nil, fmt.Errorf("analysis result is required")
	}

	graph := &Graph{
		nodes:     make(map[string]models.Node, len(result.Nodes)),
		callersOf: make(map[string][]string),
		callsFrom: make(map[string][]string),
		usesFrom:  make(map[string][]string),
		importsOf: make(map[string][]string),
	}

	for _, node := range result.Nodes {
		if node.ID == "" {
			continue
		}
		if _, exists := graph.nodes[node.ID]; exists {
			continue
		}

		graph.nodes[node.ID] = node
		if node.Kind == "function" || node.Kind == "method" {
			graph.functions = append(graph.functions, node)
		}
	}

	for _, edge := range result.Edges {
		switch edge.Kind {
		case "calls":
			if !graph.has(edge.From) || !graph.has(edge.To) {
				continue
			}
			graph.callersOf[edge.To] = append(graph.callersOf[edge.To], edge.From)
			graph.callsFrom[edge.From] = append(graph.callsFrom[edge.From], edge.To)
		case "uses":
			if !graph.has(edge.From) || !graph.has(edge.To) {
				continue
			}
			graph.usesFrom[edge.From] = append(graph.usesFrom[edge.From], edge.To)
		case "imports":
			from := strings.TrimPrefix(edge.From, "package:")
			to := strings.TrimPrefix(edge.To, "package:")
			if from == "" || to == "" {
				continue
			}
			graph.importsOf[from] = append(graph.importsOf[from], to)
		}
	}

	return graph, nil
}

// TraceCallers finds functions and methods matching the query, then lists
// each caller's callees, named types, and in-repository package imports.
func (g *Graph) TraceCallers(query TraceQuery) (TraceResult, error) {
	if g == nil {
		return TraceResult{}, fmt.Errorf("dependency graph is not configured")
	}

	query.Symbol = strings.TrimSpace(query.Symbol)
	query.Package = strings.TrimSpace(query.Package)
	query.File = strings.TrimSpace(query.File)

	if query.Symbol == "" {
		return TraceResult{}, fmt.Errorf("symbol is required")
	}

	limit := query.Limit
	if limit <= 0 {
		limit = defaultTraceLimit
	}
	if limit > maxTraceLimit {
		limit = maxTraceLimit
	}

	matched := make([]models.Node, 0)
	for _, node := range g.functions {
		if symbolMatches(node, query.Symbol) &&
			packageMatches(node.Package, query.Package) &&
			fileMatches(node.File, query.File) {
			matched = append(matched, node)
		}
	}

	result := TraceResult{
		Matches: []SymbolTrace{},
		Scope:   graphScope,
	}

	if len(matched) == 0 {
		result.Note = fmt.Sprintf(
			"no function or method matching %q in this module",
			query.Symbol,
		)
		return result, nil
	}

	var notes []string
	if len(matched) > limit {
		notes = append(notes, fmt.Sprintf(
			"showing %d of %d matching symbols; pass package or file to narrow the query",
			limit,
			len(matched),
		))
		matched = matched[:limit]
	}

	for _, node := range matched {
		callerIDs := g.callersOf[node.ID]
		trace := SymbolTrace{
			Symbol:  toSymbol(node),
			Callers: make([]CallerView, 0, len(callerIDs)),
		}

		for _, callerID := range callerIDs {
			caller, ok := g.nodes[callerID]
			if !ok {
				continue
			}

			trace.Callers = append(trace.Callers, CallerView{
				Caller:  toSymbol(caller),
				Calls:   g.related(g.callsFrom[callerID]),
				Uses:    g.related(g.usesFrom[callerID]),
				Imports: g.packageImports(caller.Package),
			})
		}

		sort.Slice(trace.Callers, func(i, j int) bool {
			if trace.Callers[i].Caller.Name == trace.Callers[j].Caller.Name {
				return trace.Callers[i].Caller.File < trace.Callers[j].Caller.File
			}
			return trace.Callers[i].Caller.Name < trace.Callers[j].Caller.Name
		})

		if len(trace.Callers) > maxCallers {
			notes = append(notes, fmt.Sprintf(
				"%s has %d callers; showing %d",
				displayName(node),
				len(trace.Callers),
				maxCallers,
			))
			trace.Callers = trace.Callers[:maxCallers]
		}

		result.Matches = append(result.Matches, trace)
	}

	if len(notes) > 0 {
		result.Note = strings.Join(notes, "; ")
	}

	return result, nil
}

func (g *Graph) has(id string) bool {
	_, ok := g.nodes[id]
	return ok
}

func (g *Graph) related(ids []string) []Symbol {
	symbols := make([]Symbol, 0, len(ids))
	seen := make(map[string]bool, len(ids))

	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true

		node, ok := g.nodes[id]
		if !ok {
			continue
		}
		symbols = append(symbols, toSymbol(node))
	}

	sort.Slice(symbols, func(i, j int) bool {
		if symbols[i].Name == symbols[j].Name {
			return symbols[i].File < symbols[j].File
		}
		return symbols[i].Name < symbols[j].Name
	})

	if len(symbols) > maxRelations {
		symbols = symbols[:maxRelations]
	}

	return symbols
}

func (g *Graph) packageImports(pkgPath string) []string {
	seen := make(map[string]bool, len(g.importsOf[pkgPath]))
	imports := make([]string, 0, len(g.importsOf[pkgPath]))
	for _, importPath := range g.importsOf[pkgPath] {
		if seen[importPath] {
			continue
		}
		seen[importPath] = true
		imports = append(imports, importPath)
	}
	sort.Strings(imports)

	if len(imports) > maxRelations {
		imports = imports[:maxRelations]
	}

	if imports == nil {
		return []string{}
	}

	return imports
}

func toSymbol(node models.Node) Symbol {
	return Symbol{
		Name:     displayName(node),
		Kind:     node.Kind,
		Package:  node.Package,
		File:     node.File,
		Position: node.Position,
	}
}

func displayName(node models.Node) string {
	if node.Receiver != "" {
		return node.Receiver + "." + node.Name
	}
	return node.Name
}

func symbolMatches(node models.Node, query string) bool {
	query = strings.TrimPrefix(strings.TrimSpace(query), "*")
	if query == "" {
		return false
	}

	if node.Name == query || displayName(node) == query {
		return true
	}

	receiver, name, ok := splitSymbol(query)
	if !ok {
		return false
	}

	return node.Name == name && node.Receiver == receiver
}

func splitSymbol(query string) (string, string, bool) {
	dot := strings.LastIndex(query, ".")
	if dot <= 0 || dot == len(query)-1 {
		return "", "", false
	}

	receiver := strings.TrimPrefix(query[:dot], "*")
	name := query[dot+1:]
	if receiver == "" || name == "" {
		return "", "", false
	}

	return receiver, name, true
}

func packageMatches(pkgPath, query string) bool {
	if query == "" {
		return true
	}

	query = strings.TrimSpace(query)
	if pkgPath == query || strings.HasSuffix(pkgPath, "/"+query) {
		return true
	}

	return path.Base(pkgPath) == query
}

func fileMatches(nodeFile, query string) bool {
	if query == "" {
		return true
	}

	nodeFile = filepath.ToSlash(nodeFile)
	query = filepath.ToSlash(strings.TrimSpace(query))

	return nodeFile == query ||
		strings.HasSuffix(nodeFile, "/"+query) ||
		filepath.Base(nodeFile) == filepath.Base(query)
}
