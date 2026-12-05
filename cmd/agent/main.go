package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Davethompson01/grato.git/internals/agent"
	"github.com/Davethompson01/grato.git/internals/analyzer"
	"github.com/Davethompson01/grato.git/internals/embeddings"
	"github.com/Davethompson01/grato.git/internals/indexing"
	"github.com/Davethompson01/grato.git/internals/openrouter"
)

func main() {
	repo := flag.String("repo", ".", "Repository to investigate")
	question := flag.String("question", "", "Question to ask GRATO")
	inspectVectors := flag.Bool(
		"inspect-vectors",
		false,
		"Inspect generated repository embeddings",
	)

	flag.Parse()

	if !*inspectVectors && *question == "" {
		fmt.Fprintln(os.Stderr, "Please provide -question or use --inspect-vectors")
		os.Exit(2)
	}

	ctx := context.Background()

	// 1. Initialize SIE.
	sieClient, err := embeddings.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// 2. Index repository and generate embeddings.
	indexedDocuments, err := indexing.IndexRepository(
		ctx,
		*repo,
		sieClient,
		indexing.Options{},
		32,
	)
	if err != nil {
		log.Fatal(err)
	}

	// 3. Inspect vectors if requested.
	if *inspectVectors {
		fmt.Println("\nGRATO VECTOR INSPECTOR")
		fmt.Println("----------------------")

		fmt.Printf("Documents indexed: %d\n", len(indexedDocuments))

		for i, doc := range indexedDocuments {
			if i >= 5 {
				break
			}

			fmt.Printf("\nDocument %d\n", i+1)
			fmt.Printf("Document: %+v\n", doc)
		}

		return
	}

	// 4. Initialize OpenRouter for agent reasoning.
	openRouterClient, err := openrouter.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	// 5. Build the in-repository call and dependency graph.
	fmt.Println("Building dependency graph...")

	analysis, err := analyzer.Analyze(*repo)
	if err != nil {
		log.Fatal(err)
	}

	dependencyGraph, err := analyzer.NewGraph(analysis)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(
		"Dependency graph: %d nodes, %d edges\n",
		len(analysis.Nodes),
		len(analysis.Edges),
	)

	// 6. Initialize semantic code retriever.
	retriever, err := agent.NewSIECodeRetriever(
		sieClient,
		indexedDocuments,
	)
	if err != nil {
		log.Fatal(err)
	}

	// 7. Initialize GRATO agent.
	grato := agent.NewAgent(
		openRouterClient,
		retriever,
		dependencyGraph,
	)

	// 8. Ask GRATO.
	answer, err := grato.Run(ctx, *question)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nGRATO:")
	fmt.Println(answer)
}
