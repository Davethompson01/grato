package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Davethompson01/grato.git/internals/openrouter"
)

type SearchResult struct {
	File    string  `json:"file"`
	Symbol  string  `json:"symbol"`
	Content string  `json:"content"`
	Score   float64 `json:"score"`
}

type CodeRetriever interface {
	Search(
		ctx context.Context,
		query string,
		limit int,
	) ([]SearchResult, error)
}

// Describes the tool to the model.
func SearchCodeDefinition() openrouter.Tool {
	return openrouter.Tool{
		Type: "function",
		Function: openrouter.FunctionDef{
			Name:        "search_code",
			Description: "Search the repository for semantically relevant code.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Natural language code search query",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of results",
					},
				},
				"required":             []string{"query"},
				"additionalProperties": false,
			},
		},
	}
}

// Executes the tool inside GRATO.
func SearchCodeTool(
	retriever CodeRetriever,
) ToolExecutor {

	return func(
		ctx context.Context,
		raw json.RawMessage,
	) (any, error) {

		if retriever == nil {
			return nil, fmt.Errorf("code retriever is not configured")
		}

		var args struct {
			Query string `json:"query"`
			Limit int    `json:"limit"`
		}

		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, fmt.Errorf("invalid search_code arguments: %w", err)
		}

		args.Query = strings.TrimSpace(args.Query)

		if args.Query == "" {
			return nil, fmt.Errorf("query is required")
		}

		if args.Limit <= 0 {
			args.Limit = 10
		}

		if args.Limit > 20 {
			args.Limit = 20
		}

		return retriever.Search(
			ctx,
			args.Query,
			args.Limit,
		)
	}
}
