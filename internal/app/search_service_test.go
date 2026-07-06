package app

import (
	"context"
	"errors"
	"testing"

	"github.com/orhan17/rag-service/internal/adapters/outbound/mock"
	"github.com/orhan17/rag-service/internal/domain"
)

func TestSearch_RanksBySimilarity(t *testing.T) {
	store := &mock.VectorStore{}
	chunks := []domain.Chunk{
		{DocumentID: "d", Index: 0, Text: "x axis"},
		{DocumentID: "d", Index: 1, Text: "y axis"},
		{DocumentID: "d", Index: 2, Text: "z axis"},
	}
	embs := [][]float32{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	if err := store.Upsert(context.Background(), chunks, embs); err != nil {
		t.Fatalf("seed upsert: %v", err)
	}

	emb := &mock.Embedder{EmbedFunc: func(_ context.Context, texts []string) ([][]float32, error) {
		return [][]float32{{0, 1, 0}}, nil
	}}
	svc := NewSearchService(emb, store)

	results, err := svc.Search(context.Background(), "which axis?", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want topK=2", len(results))
	}
	if results[0].Chunk.Text != "y axis" {
		t.Errorf("top result = %q, want %q", results[0].Chunk.Text, "y axis")
	}
	if results[0].Score < results[1].Score {
		t.Errorf("results not sorted by descending score: %v < %v", results[0].Score, results[1].Score)
	}
}

func TestSearch_Validation(t *testing.T) {
	svc := NewSearchService(&mock.Embedder{}, &mock.VectorStore{})

	tests := []struct {
		name    string
		query   string
		topK    int
		wantErr error
	}{
		{"empty query", "   ", 5, domain.ErrEmptyQuery},
		{"zero topK", "hello", 0, domain.ErrInvalidTopK},
		{"negative topK", "hello", -1, domain.ErrInvalidTopK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Search(context.Background(), tt.query, tt.topK)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestSearch_EmbedError_Propagates(t *testing.T) {
	emb := &mock.Embedder{EmbedFunc: func(context.Context, []string) ([][]float32, error) {
		return nil, errors.New("boom")
	}}
	svc := NewSearchService(emb, &mock.VectorStore{})
	if _, err := svc.Search(context.Background(), "q", 3); err == nil {
		t.Fatal("expected error, got nil")
	}
}
