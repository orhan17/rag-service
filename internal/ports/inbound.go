package ports

import (
	"context"

	"github.com/orhan17/rag-service/internal/domain"
)

// IngestResult reports the outcome of ingesting a document.
type IngestResult struct {
	DocumentID string
	ChunkCount int
}

// IngestUseCase chunks a document, embeds each chunk, and stores the vectors.
type IngestUseCase interface {
	Ingest(ctx context.Context, doc domain.Document) (IngestResult, error)
}

// SearchUseCase embeds a query and returns the topK most similar chunks.
type SearchUseCase interface {
	Search(ctx context.Context, query string, topK int) ([]domain.SearchResult, error)
}

// AskUseCase retrieves context and streams a grounded RAG answer; cancelling ctx
// stops the stream.
type AskUseCase interface {
	Ask(ctx context.Context, question string, topK int) (<-chan StreamToken, error)
}
