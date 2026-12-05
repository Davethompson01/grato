package agent

import (
	"context"
	"encoding/json"

	"github.com/Davethompson01/grato.git/internals/openrouter"
)

type ToolExecutor func(
	ctx context.Context,
	args json.RawMessage,
) (any, error)

type Registry struct {
	Definitions []openrouter.Tool
	Executors   map[string]ToolExecutor
}

func NewRegistry() *Registry {
	return &Registry{
		Executors: make(map[string]ToolExecutor),
	}
}

func (r *Registry) Register(
	definition openrouter.Tool,
	executor ToolExecutor,
) {
	r.Definitions = append(r.Definitions, definition)
	r.Executors[definition.Function.Name] = executor
}
