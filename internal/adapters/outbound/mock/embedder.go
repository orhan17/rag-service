package mock

import (
	"context"
	"sync"

	"github.com/orhan17/rag-service/internal/ports"
)

// Embedder is an in-memory ports.Embedder for tests; it counts calls so tests
// can assert the cache-hit path never reaches it. Override EmbedFunc to control it.
type Embedder struct {
	EmbedFunc func(ctx context.Context, texts []string) ([][]float32, error)

	mu         sync.Mutex
	Calls      int
	EmbedTexts []string
}

var _ ports.Embedder = (*Embedder)(nil)

func (m *Embedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	m.mu.Lock()
	m.Calls++
	m.EmbedTexts = append(m.EmbedTexts, texts...)
	m.mu.Unlock()

	if m.EmbedFunc != nil {
		return m.EmbedFunc(ctx, texts)
	}
	out := make([][]float32, len(texts))
	for i, t := range texts {
		out[i] = DeterministicVector(t)
	}
	return out, nil
}

func (m *Embedder) CallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Calls
}

// DeterministicVector maps text to a stable fixed-dimension vector for tests.
func DeterministicVector(text string) []float32 {
	v := make([]float32, 3)
	for i, r := range text {
		v[i%3] += float32(r)
	}
	return v
}
