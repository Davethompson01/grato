package agent

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/Davethompson01/grato.git/internals/embeddings"
	"github.com/Davethompson01/grato.git/internals/indexing"
)

type SIECodeRetriever struct {
	client    *embeddings.Client
	documents []indexing.IndexedDocument
}

func NewSIECodeRetriever(
	client *embeddings.Client,
	documents []indexing.IndexedDocument,
) (*SIECodeRetriever, error) {
	if client == nil {
		return nil, fmt.Errorf("SIE embedding client is required")
	}

	if len(documents) == 0 {
		return nil, fmt.Errorf("indexed documents are required")
	}

	return &SIECodeRetriever{
		client:    client,
		documents: documents,
	}, nil
}

func (r *SIECodeRetriever) Search(
	ctx context.Context,
	query string,
	limit int,
) ([]SearchResult, error) {
	if r == nil || r.client == nil {
		return nil, fmt.Errorf("SIE retriever is not configured")
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("search query is required")
	}

	if limit <= 0 {
		limit = 10
	}

	// 1. Generate embedding for the search query.
	vectors, err := r.client.Encode(ctx, []embeddings.Input{
		{
			ID:   "grato-search-query",
			Text: query,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("encode search query: %w", err)
	}

	if len(vectors) != 1 {
		return nil, fmt.Errorf("expected one query embedding, got %d", len(vectors))
	}

	queryVector := vectors[0].Values

	// 2. Compare query embedding against indexed documents.
	results := make([]SearchResult, 0, len(r.documents))

	for _, indexed := range r.documents {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		score, err := cosineSimilarity(
			queryVector,
			indexed.Vector.Values,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"compare document %s: %w",
				indexed.Document.ID,
				err,
			)
		}

		results = append(results, SearchResult{
			File:    indexed.Document.FilePath,
			Symbol:  indexed.Document.Symbol,
			Content: indexed.Document.Content,
			Score:   score,
		})
	}

	// 3. Rank by similarity.
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// 4. Return the highest-ranking documents.
	if limit > len(results) {
		limit = len(results)
	}

	return results[:limit], nil
}

func cosineSimilarity(a, b []float32) (float64, error) {
	if len(a) == 0 || len(b) == 0 {
		return 0, fmt.Errorf("empty embedding vector")
	}

	if len(a) != len(b) {
		return 0, fmt.Errorf(
			"embedding dimension mismatch: %d != %d",
			len(a),
			len(b),
		)
	}

	var dotProduct, normA, normB float64

	for i := range a {
		x := float64(a[i])
		y := float64(b[i])

		dotProduct += x * y
		normA += x * x
		normB += y * y
	}

	if normA == 0 || normB == 0 {
		return 0, fmt.Errorf("zero-magnitude embedding vector")
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}
