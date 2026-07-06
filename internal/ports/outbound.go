package ports

import (
	"context"

	"github.com/orhan17/rag-service/internal/domain"
)

// Embedder turns text into embedding vectors, one per input in order.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// VectorStore persists chunk embeddings and serves cosine similarity search.
type VectorStore interface {
	Upsert(ctx context.Context, chunks []domain.Chunk, embeddings [][]float32) error
	Search(ctx context.Context, embedding []float32, topK int) ([]domain.SearchResult, error)
}

// EmbeddingCache stores chunk embeddings by a caller-computed key. A miss is
// (nil, false, nil).
type EmbeddingCache interface {
	Get(ctx context.Context, key string) (embedding []float32, ok bool, err error)
	Set(ctx context.Context, key string, embedding []float32) error
}

// StreamToken is one item from an LLM stream; a non-nil Err ends the stream.
type StreamToken struct {
	Text string
	Err  error
}

// LLMClient produces a grounded answer from a prompt, streamed token by token.
type LLMClient interface {
	Stream(ctx context.Context, prompt string) (<-chan StreamToken, error)
}
