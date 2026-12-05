package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Davethompson01/grato.git/internals/analyzer"
	"github.com/Davethompson01/grato.git/internals/openrouter"
)

// CallerTracer looks up who calls a symbol and what that caller depends on.
type CallerTracer interface {
	TraceCallers(query analyzer.TraceQuery) (analyzer.TraceResult, error)
}

func TraceCallersDefinition() openrouter.Tool {
	return openrouter.Tool{
		Type: "function",
		Function: openrouter.FunctionDef{
			Name:        "trace_callers",
			Description: "Find which in-repository functions call a symbol, and for each caller report the functions it calls, the named types it uses, and the in-repository packages its package imports. Standard library and third-party calls are omitted. Use this when asked what calls a symbol or what a caller depends on.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"symbol": map[string]any{
						"type":        "string",
						"description": "Function or method name, such as Run or Agent.Run",
					},
					"package": map[string]any{
						"type":        "string",
						"description": "Optional package name or import path when several symbols match",
					},
					"file": map[string]any{
						"type":        "string",
						"description": "Optional file path or file name when several symbols match",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of matching symbols to return",
					},
				},
				"required":             []string{"symbol"},
				"additionalProperties": false,
			},
		},
	}
}

func TraceCallersTool(tracer CallerTracer) ToolExecutor {
	return func(
		ctx context.Context,
		raw json.RawMessage,
	) (any, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if tracer == nil {
			return nil, fmt.Errorf("dependency graph is not configured")
		}

		var args struct {
			Symbol  string `json:"symbol"`
			Package string `json:"package"`
			File    string `json:"file"`
			Limit   int    `json:"limit"`
		}

		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, fmt.Errorf("invalid trace_callers arguments: %w", err)
		}

		args.Symbol = strings.TrimSpace(args.Symbol)
		if args.Symbol == "" {
			return nil, fmt.Errorf("symbol is required")
		}

		return tracer.TraceCallers(analyzer.TraceQuery{
			Symbol:  args.Symbol,
			Package: args.Package,
			File:    args.File,
			Limit:   args.Limit,
		})
	}
}
