package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

// SearchService embeds a query and runs vector similarity search.
type SearchService struct {
	embedder ports.Embedder
	store    ports.VectorStore
}

var _ ports.SearchUseCase = (*SearchService)(nil)

func NewSearchService(embedder ports.Embedder, store ports.VectorStore) *SearchService {
	return &SearchService{embedder: embedder, store: store}
}

// Search returns the topK most similar chunks. Queries are not cached.
func (s *SearchService) Search(ctx context.Context, query string, topK int) ([]domain.SearchResult, error) {
	if strings.TrimSpace(query) == "" {
		return nil, domain.ErrEmptyQuery
	}
	if topK <= 0 {
		return nil, domain.ErrInvalidTopK
	}

	embs, err := s.embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(embs) != 1 {
		return nil, fmt.Errorf("embedder returned %d vectors for 1 query", len(embs))
	}

	results, err := s.store.Search(ctx, embs[0], topK)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}
	return results, nil
}
