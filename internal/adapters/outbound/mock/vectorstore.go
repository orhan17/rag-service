package mock

import (
	"context"
	"math"
	"sort"
	"sync"

	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

// VectorStore is an in-memory ports.VectorStore for tests; Search ranks by
// cosine similarity. Override UpsertFunc/SearchFunc for custom behavior.
type VectorStore struct {
	UpsertFunc func(ctx context.Context, chunks []domain.Chunk, embeddings [][]float32) error
	SearchFunc func(ctx context.Context, embedding []float32, topK int) ([]domain.SearchResult, error)

	mu         sync.Mutex
	chunks     []domain.Chunk
	embeddings [][]float32
}

var _ ports.VectorStore = (*VectorStore)(nil)

func (m *VectorStore) Upsert(ctx context.Context, chunks []domain.Chunk, embeddings [][]float32) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, chunks, embeddings)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chunks = append(m.chunks, chunks...)
	m.embeddings = append(m.embeddings, embeddings...)
	return nil
}

func (m *VectorStore) Search(ctx context.Context, embedding []float32, topK int) ([]domain.SearchResult, error) {
	if m.SearchFunc != nil {
		return m.SearchFunc(ctx, embedding, topK)
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	results := make([]domain.SearchResult, len(m.chunks))
	for i, c := range m.chunks {
		results[i] = domain.SearchResult{Chunk: c, Score: cosine(embedding, m.embeddings[i])}
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	if topK < len(results) {
		results = results[:topK]
	}
	return results, nil
}

func (m *VectorStore) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.chunks)
}

func cosine(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return float32(dot / (math.Sqrt(na) * math.Sqrt(nb)))
}
