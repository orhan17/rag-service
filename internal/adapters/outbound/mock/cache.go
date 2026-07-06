package mock

import (
	"context"
	"sync"

	"github.com/orhan17/rag-service/internal/ports"
)

// EmbeddingCache is an in-memory ports.EmbeddingCache for tests; Seed preloads
// entries to exercise the cache-hit path.
type EmbeddingCache struct {
	GetFunc func(ctx context.Context, key string) ([]float32, bool, error)
	SetFunc func(ctx context.Context, key string, embedding []float32) error

	mu   sync.Mutex
	data map[string][]float32
	Gets int
	Sets int
}

var _ ports.EmbeddingCache = (*EmbeddingCache)(nil)

func NewEmbeddingCache() *EmbeddingCache {
	return &EmbeddingCache{data: map[string][]float32{}}
}

// Seed preloads an entry so a later Get is a hit.
func (m *EmbeddingCache) Seed(key string, embedding []float32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = embedding
}

func (m *EmbeddingCache) Get(ctx context.Context, key string) ([]float32, bool, error) {
	if m.GetFunc != nil {
		return m.GetFunc(ctx, key)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Gets++
	emb, ok := m.data[key]
	return emb, ok, nil
}

func (m *EmbeddingCache) Set(ctx context.Context, key string, embedding []float32) error {
	if m.SetFunc != nil {
		return m.SetFunc(ctx, key, embedding)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Sets++
	m.data[key] = embedding
	return nil
}
