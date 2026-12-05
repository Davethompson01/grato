package indexing

import (
	"context"
	"fmt"

	"github.com/Davethompson01/grato.git/internals/embeddings"
)

type IndexedDocument struct {
	Document CodeDocument
	Vector   embeddings.Vector
}

func IndexRepository(
	ctx context.Context,
	root string,
	client *embeddings.Client,
	options Options,
	batchSize int,
) ([]IndexedDocument, error) {
	if client == nil {
		return nil, fmt.Errorf("embedding client is required")
	}

	if batchSize <= 0 {
		batchSize = 32
	}

	// 1. Extract code documents.
	documents, err := ChunkRepository(ctx, root, options)
	if err != nil {
		return nil, fmt.Errorf("chunk repository: %w", err)
	}

	fmt.Printf("Code documents generated: %d\n", len(documents))

	if len(documents) == 0 {
		return nil, nil
	}

	indexed := make([]IndexedDocument, 0, len(documents))

	// 2. Encode documents in batches.
	for start := 0; start < len(documents); start += batchSize {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		end := start + batchSize
		if end > len(documents) {
			end = len(documents)
		}

		batch := documents[start:end]
		inputs := make([]embeddings.Input, 0, len(batch))

		for _, document := range batch {
			inputs = append(inputs, embeddings.Input{
				ID:   document.ID,
				Text: document.EmbeddingText(),
			})
		}

		vectors, err := client.Encode(ctx, inputs)
		if err != nil {
			return nil, fmt.Errorf(
				"encode batch starting at document %d: %w",
				start,
				err,
			)
		}

		for i, vector := range vectors {
			indexed = append(indexed, IndexedDocument{
				Document: batch[i],
				Vector:   vector,
			})
		}

		fmt.Printf(
			"Embeddings generated: %d/%d\n",
			len(indexed),
			len(documents),
		)
	}

	return indexed, nil
}
