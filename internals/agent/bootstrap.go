package agent

import (
	"github.com/Davethompson01/grato.git/internals/openrouter"
)

func NewAgent(
	client *openrouter.Client,
	retriever CodeRetriever,
	tracer CallerTracer,
) *Agent {

	registry := NewRegistry()

	registry.Register(
		SearchCodeDefinition(),
		SearchCodeTool(retriever),
	)

	registry.Register(
		TraceCallersDefinition(),
		TraceCallersTool(tracer),
	)

	return &Agent{
		Client:   client,
		Registry: registry,
	}
}
