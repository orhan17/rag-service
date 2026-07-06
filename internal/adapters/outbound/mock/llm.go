package mock

import (
	"context"
	"sync"

	"github.com/orhan17/rag-service/internal/ports"
)

// LLMClient is an in-memory ports.LLMClient for tests; it streams Tokens and
// captures the prompt. Override StreamFunc for custom behavior.
type LLMClient struct {
	Tokens     []string
	StreamFunc func(ctx context.Context, prompt string) (<-chan ports.StreamToken, error)

	mu     sync.Mutex
	Prompt string
	Calls  int
}

var _ ports.LLMClient = (*LLMClient)(nil)

func (m *LLMClient) Stream(ctx context.Context, prompt string) (<-chan ports.StreamToken, error) {
	m.mu.Lock()
	m.Prompt = prompt
	m.Calls++
	m.mu.Unlock()

	if m.StreamFunc != nil {
		return m.StreamFunc(ctx, prompt)
	}

	ch := make(chan ports.StreamToken)
	go func() {
		defer close(ch)
		for _, t := range m.Tokens {
			select {
			case <-ctx.Done():
				select {
				case ch <- ports.StreamToken{Err: ctx.Err()}:
				default:
				}
				return
			case ch <- ports.StreamToken{Text: t}:
			}
		}
	}()
	return ch, nil
}

func (m *LLMClient) LastPrompt() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Prompt
}
