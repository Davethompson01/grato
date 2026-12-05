package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Davethompson01/grato.git/internals/embeddings"
	"github.com/Davethompson01/grato.git/internals/indexing"
)

func main() {
	root := "."

	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	client, err := embeddings.NewClientFromEnv()
	if err != nil {
		fmt.Printf("SIE client error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Starting GRATO semantic indexing...")

	indexed, err := indexing.IndexRepository(
		ctx,
		root,
		client,
		indexing.Options{
			IncludeTests: false,
		},
		32,
	)
	if err != nil {
		fmt.Printf("Indexing failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nSemantic indexing completed.\n")
	fmt.Printf("Documents indexed: %d\n", len(indexed))

	if len(indexed) > 0 {
		fmt.Printf("First document: %s\n", indexed[0].Document.Symbol)
		fmt.Printf("Embedding dimensions: %d\n", indexed[0].Vector.Dimensions)
	}
}
