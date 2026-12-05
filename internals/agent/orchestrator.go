package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Davethompson01/grato.git/internals/openrouter"
)

type Agent struct {
	Client   *openrouter.Client
	Registry *Registry
}

func (a *Agent) Run(
	ctx context.Context,
	question string,
) (string, error) {

	messages := []openrouter.Message{
		{
			Role:    "system",
			Content: SystemPrompt,
		},
		{
			Role:    "user",
			Content: question,
		},
	}

	const maxIterations = 8

	for i := 0; i < maxIterations; i++ {

		response, err := a.Client.Chat(
			ctx,
			openrouter.ChatRequest{
				Model:    a.Client.Model,
				Messages: messages,
				Tools:    a.Registry.Definitions,
			},
		)

		if err != nil {
			return "", err
		}

		message := response.Choices[0].Message

		messages = append(messages, message)

		if len(message.ToolCalls) == 0 {
			return message.Content, nil
		}

		for _, call := range message.ToolCalls {

			executor, exists :=
				a.Registry.Executors[call.Function.Name]

			if !exists {
				return "", fmt.Errorf(
					"unknown tool: %s",
					call.Function.Name,
				)
			}

			result, err := executor(
				ctx,
				json.RawMessage(call.Function.Arguments),
			)

			if err != nil {
				result = map[string]string{
					"error": err.Error(),
				}
			}

			encoded, err := json.Marshal(result)
			if err != nil {
				return "", err
			}

			messages = append(
				messages,
				openrouter.Message{
					Role:       "tool",
					ToolCallID: call.ID,
					Content:    string(encoded),
				},
			)
		}
	}

	return "", fmt.Errorf(
		"agent reached maximum iterations",
	)
}
