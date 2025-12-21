package agent

import (
	"context"
	"fmt"
	"strings"

	"go.jetify.com/ai/api"
	claudecode "go.jetify.com/ai/provider/anthropic-claudecode"
)

// Agent wraps the Claude Code language model for problem generation and hints
type Agent struct {
	model api.LanguageModel
}

// New creates a new Agent using Claude Code CLI
func New() (*Agent, error) {
	model := claudecode.NewLanguageModel("sonnet")
	return &Agent{model: model}, nil
}

// NewWithModel creates an Agent with a specific model
func NewWithModel(modelID string) (*Agent, error) {
	model := claudecode.NewLanguageModel(modelID)
	return &Agent{model: model}, nil
}

// Generate sends a message and returns the complete response
func (a *Agent) Generate(ctx context.Context, messages []api.Message, opts api.CallOptions) (*api.Response, error) {
	return a.model.Generate(ctx, messages, opts)
}

// Stream sends a message and returns a streaming response
func (a *Agent) Stream(ctx context.Context, messages []api.Message, opts api.CallOptions) (*api.StreamResponse, error) {
	return a.model.Stream(ctx, messages, opts)
}

// Chat is a convenience method for single-turn conversation
func (a *Agent) Chat(ctx context.Context, userMessage string) (string, error) {
	messages := []api.Message{
		&api.UserMessage{
			Content: api.ContentFromText(userMessage),
		},
	}

	resp, err := a.model.Generate(ctx, messages, api.CallOptions{})
	if err != nil {
		return "", fmt.Errorf("generate failed: %w", err)
	}

	return extractText(resp), nil
}

// ChatWithSystem sends a message with a system prompt
func (a *Agent) ChatWithSystem(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	messages := []api.Message{
		&api.SystemMessage{Content: systemPrompt},
		&api.UserMessage{
			Content: api.ContentFromText(userMessage),
		},
	}

	resp, err := a.model.Generate(ctx, messages, api.CallOptions{})
	if err != nil {
		return "", fmt.Errorf("generate failed: %w", err)
	}

	return extractText(resp), nil
}

// extractText extracts all text content from a response
func extractText(resp *api.Response) string {
	if resp == nil {
		return ""
	}

	var parts []string
	for _, block := range resp.Content {
		if textBlock, ok := block.(*api.TextBlock); ok {
			parts = append(parts, textBlock.Text)
		}
	}
	return strings.Join(parts, "")
}
