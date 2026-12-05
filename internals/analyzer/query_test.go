package analyzer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTraceCallersOnModule(t *testing.T) {
	root := t.TempDir()

	mustWrite(t, filepath.Join(root, "go.mod"), "module example.com/demo\n\ngo 1.22\n")
	mustWrite(t, filepath.Join(root, "a", "a.go"), `package a

type Store struct{}

func Target(s Store) {}

func Caller() {
	var s Store
	Target(s)
	local()
}

func local() {}

func (s *Store) Load() {
	Target(Store{})
}
`)
	mustWrite(t, filepath.Join(root, "b", "b.go"), `package b

import "example.com/demo/a"

func Entry() {
	a.Caller()
}
`)

	result, err := Analyze(root)
	if err != nil {
		t.Fatal(err)
	}

	graph, err := NewGraph(result)
	if err != nil {
		t.Fatal(err)
	}

	target, err := graph.TraceCallers(TraceQuery{Symbol: "Target"})
	if err != nil {
		t.Fatal(err)
	}
	if len(target.Matches) != 1 {
		t.Fatalf("Target matches = %d, want 1", len(target.Matches))
	}

	callers := callerNames(target.Matches[0])
	if !containsAll(callers, "Caller", "Store.Load") {
		t.Fatalf("Target callers = %v", callers)
	}

	caller := mustCaller(t, target.Matches[0], "Caller")
	if !hasSymbol(caller.Calls, "Target") || !hasSymbol(caller.Calls, "local") {
		t.Fatalf("Caller calls = %+v", caller.Calls)
	}
	if !hasSymbol(caller.Uses, "Store") {
		t.Fatalf("Caller uses = %+v", caller.Uses)
	}

	load := mustCaller(t, target.Matches[0], "Store.Load")
	if !hasSymbol(load.Calls, "Target") {
		t.Fatalf("Store.Load calls = %+v", load.Calls)
	}

	traced, err := graph.TraceCallers(TraceQuery{Symbol: "Store.Load"})
	if err != nil {
		t.Fatal(err)
	}
	if len(traced.Matches) != 1 || traced.Matches[0].Symbol.Name != "Store.Load" {
		t.Fatalf("Store.Load trace = %+v", traced.Matches)
	}

	entryTrace, err := graph.TraceCallers(TraceQuery{Symbol: "Caller"})
	if err != nil {
		t.Fatal(err)
	}
	if len(entryTrace.Matches) != 1 {
		t.Fatalf("Caller matches = %d", len(entryTrace.Matches))
	}

	entry := mustCaller(t, entryTrace.Matches[0], "Entry")
	if !hasSymbol(entry.Calls, "Caller") {
		t.Fatalf("Entry calls = %+v", entry.Calls)
	}
	if !containsAll(entry.Imports, "example.com/demo/a") {
		t.Fatalf("Entry imports = %v", entry.Imports)
	}

	narrowed, err := graph.TraceCallers(TraceQuery{
		Symbol:  "Caller",
		Package: "b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(narrowed.Matches) != 0 {
		t.Fatalf("package filter matched %+v", narrowed.Matches)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func callerNames(trace SymbolTrace) []string {
	names := make([]string, 0, len(trace.Callers))
	for _, caller := range trace.Callers {
		names = append(names, caller.Caller.Name)
	}
	return names
}

func mustCaller(t *testing.T, trace SymbolTrace, name string) CallerView {
	t.Helper()

	for _, caller := range trace.Callers {
		if caller.Caller.Name == name {
			return caller
		}
	}

	t.Fatalf("missing caller %s in %+v", name, trace.Callers)
	return CallerView{}
}

func hasSymbol(symbols []Symbol, name string) bool {
	for _, symbol := range symbols {
		if symbol.Name == name {
			return true
		}
	}
	return false
}

func containsAll(values []string, want ...string) bool {
	for _, item := range want {
		found := false
		for _, value := range values {
			if value == item {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
