// package main

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"os"

// 	"github.com/Davethompson01/grato.git/internals/worker"
// )

// func main() {
// 	if len(os.Args) < 2 {
// 		fmt.Println("Usage: go run ./cmd/api <repository-path>")
// 		os.Exit(1)
// 	}

// 	repositoryPath := os.Args[1]

// 	ctx := context.Background()

// 	w := worker.New()
// 	w.Start(ctx)

// 	fmt.Printf("Starting analysis: %s\n", repositoryPath)

// 	result, err := w.Submit(ctx, repositoryPath)
// 	if err != nil {
// 		fmt.Printf("Analysis failed: %v\n", err)
// 		os.Exit(1)
// 	}

// 	output, err := json.MarshalIndent(result, "", "  ")
// 	if err != nil {
// 		fmt.Printf("JSON serialization failed: %v\n", err)
// 		os.Exit(1)
// 	}

// 	fmt.Println(string(output))
// 	fmt.Println("\nAnalysis completed successfully.")
// }

package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/Davethompson01/grato.git/internals/output"
	"github.com/Davethompson01/grato.git/internals/worker"
)

func main() {
	// 1. Define CLI flags.
	outputFlag := flag.String(
		"output",
		"",
		"Custom directory for analysis results",
	)

	flag.Parse()

	// 2. Get repository path.
	args := flag.Args()

	root := "."
	if len(args) > 0 {
		root = args[0]
	}

	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, "Usage: grato [repository] [--output directory]")
		os.Exit(2)
	}

	// 3. Resolve output directory.
	outputPath, err := output.ResolveOutputPath(root, *outputFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Output error: %v\n", err)
		os.Exit(1)
	}

	// w := worker.New(outputPath)

	fmt.Println("Starting GRATO analysis...")
	fmt.Println("Repository:", root)
	fmt.Println("Output:", outputPath)

	// 4. Initialize worker.
	ctx := context.Background()

	w := worker.New(outputPath)
	w.Start(ctx)

	// 5. Submit repository for analysis.
	result, err := w.Submit(ctx, root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Analysis failed: %v\n", err)
		os.Exit(1)
	}

	// 6. Display results.
	fmt.Println("\nAnalysis completed successfully.")
	fmt.Printf("Repository: %s\n", result.Repository.Root)
	fmt.Printf("Files scanned: %d\n", result.Repository.Count)
	fmt.Printf("Files parsed: %d\n", result.Parsing.Parsed)
	fmt.Printf("Parse failures: %d\n", result.Parsing.Failed)
	fmt.Printf("Packages analyzed: %d\n", len(result.Analysis.Packages))
	fmt.Printf("Output: %s\n", outputPath)
}
