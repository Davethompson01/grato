package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Davethompson01/grato.git/internals/output"
	"github.com/Davethompson01/grato.git/internals/worker"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./cmd/api <repository-path>")
		os.Exit(1)
	}

	repositoryPath := os.Args[1]

	ctx := context.Background()

	w := worker.New()
	w.Start(ctx)

	fmt.Println("Starting GRATO analysis...")

	result, err := w.Submit(ctx, repositoryPath)
	if err != nil {
		fmt.Printf("Analysis failed: %v\n", err)
		os.Exit(1)
	}

	outputPath, err := output.WriteJSON(
		result.Repository.Root,
		result,
	)

	if err != nil {
		fmt.Printf("Failed to save analysis: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Analysis completed successfully.")
	fmt.Printf("Repository: %s\n", result.Repository.Root)
	fmt.Printf("Files scanned: %d\n", result.Repository.Count)
	fmt.Printf("Files parsed: %d\n", result.Parsing.Parsed)
	fmt.Printf("Parse failures: %d\n", result.Parsing.Failed)
	fmt.Printf("Packages analyzed: %d\n", len(result.Analysis.Packages))
	fmt.Printf("Output: %s\n", outputPath)
}
