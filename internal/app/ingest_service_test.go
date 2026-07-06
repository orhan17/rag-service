package app

import (
	"context"
	"errors"
	"testing"

	"github.com/orhan17/rag-service/internal/adapters/outbound/mock"
	"github.com/orhan17/rag-service/internal/domain"
)

const testModel = "test-embed-model"

func testChunkCfg() domain.ChunkConfig { return domain.ChunkConfig{Size: 2, Overlap: 0} }

func fixedID(id string) func() string { return func() string { return id } }

func newIngestFixture() (*IngestService, *mock.Embedder, *mock.EmbeddingCache, *mock.VectorStore) {
	emb := &mock.Embedder{}
	cache := mock.NewEmbeddingCache()
	store := &mock.VectorStore{}
	svc := NewIngestService(emb, cache, store, testModel, testChunkCfg(), fixedID("doc-1"))
	return svc, emb, cache, store
}

func TestIngest_AllMiss_EmbedsAndStores(t *testing.T) {
	svc, emb, cache, store := newIngestFixture()

	res, err := svc.Ingest(context.Background(), domain.Document{Text: "a b c d e f"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.DocumentID != "doc-1" {
		t.Errorf("DocumentID = %q, want doc-1", res.DocumentID)
	}
	if res.ChunkCount != 3 {
		t.Errorf("ChunkCount = %d, want 3", res.ChunkCount)
	}
	if emb.CallCount() != 1 {
		t.Errorf("Embed calls = %d, want 1 (single batch)", emb.CallCount())
	}
	if len(emb.EmbedTexts) != 3 {
		t.Errorf("embedded %d texts, want 3", len(emb.EmbedTexts))
	}
	if store.Len() != 3 {
		t.Errorf("stored %d chunks, want 3", store.Len())
	}
	if cache.Sets != 3 {
		t.Errorf("cache Sets = %d, want 3", cache.Sets)
	}
}

func TestIngest_CacheHit_SkipsEmbedder(t *testing.T) {
	svc, emb, cache, store := newIngestFixture()

	doc := domain.Document{ID: "d1", Text: "a b c d e f"}
	chunks, err := domain.ChunkDocument(doc, testChunkCfg())
	if err != nil {
		t.Fatalf("chunking failed: %v", err)
	}
	for _, c := range chunks {
		cache.Seed(cacheKey(testModel, c.Text), mock.DeterministicVector(c.Text))
	}

	res, err := svc.Ingest(context.Background(), doc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if emb.CallCount() != 0 {
		t.Fatalf("Embed calls = %d, want 0 on full cache hit", emb.CallCount())
	}
	if res.ChunkCount != len(chunks) {
		t.Errorf("ChunkCount = %d, want %d", res.ChunkCount, len(chunks))
	}
	if store.Len() != len(chunks) {
		t.Errorf("stored %d chunks, want %d", store.Len(), len(chunks))
	}
}

func TestIngest_PartialHit_EmbedsOnlyMisses(t *testing.T) {
	svc, emb, cache, store := newIngestFixture()

	doc := domain.Document{ID: "d1", Text: "a b c d e f"}
	chunks, _ := domain.ChunkDocument(doc, testChunkCfg())
	cache.Seed(cacheKey(testModel, chunks[0].Text), mock.DeterministicVector(chunks[0].Text))

	if _, err := svc.Ingest(context.Background(), doc); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if emb.CallCount() != 1 {
		t.Errorf("Embed calls = %d, want 1", emb.CallCount())
	}
	if len(emb.EmbedTexts) != 2 {
		t.Errorf("embedded %d texts, want 2 (only misses)", len(emb.EmbedTexts))
	}
	if store.Len() != 3 {
		t.Errorf("stored %d chunks, want 3", store.Len())
	}
}

func TestIngest_EmptyDocument(t *testing.T) {
	svc, emb, _, store := newIngestFixture()

	_, err := svc.Ingest(context.Background(), domain.Document{Text: "   \n\t "})
	if !errors.Is(err, domain.ErrEmptyDocument) {
		t.Fatalf("err = %v, want ErrEmptyDocument", err)
	}
	if emb.CallCount() != 0 {
		t.Errorf("Embed calls = %d, want 0", emb.CallCount())
	}
	if store.Len() != 0 {
		t.Errorf("stored %d chunks, want 0", store.Len())
	}
}

func TestIngest_InvalidChunkConfig(t *testing.T) {
	emb := &mock.Embedder{}
	cache := mock.NewEmbeddingCache()
	store := &mock.VectorStore{}
	badCfg := domain.ChunkConfig{Size: 2, Overlap: 2}
	svc := NewIngestService(emb, cache, store, testModel, badCfg, fixedID("doc-1"))

	_, err := svc.Ingest(context.Background(), domain.Document{Text: "a b c"})
	if !errors.Is(err, domain.ErrInvalidChunkConfig) {
		t.Fatalf("err = %v, want ErrInvalidChunkConfig", err)
	}
}

func TestIngest_EmbedError_Propagates(t *testing.T) {
	emb := &mock.Embedder{EmbedFunc: func(context.Context, []string) ([][]float32, error) {
		return nil, errors.New("boom")
	}}
	cache := mock.NewEmbeddingCache()
	store := &mock.VectorStore{}
	svc := NewIngestService(emb, cache, store, testModel, testChunkCfg(), fixedID("doc-1"))

	if _, err := svc.Ingest(context.Background(), domain.Document{Text: "a b c d"}); err == nil {
		t.Fatal("expected error, got nil")
	}
	if store.Len() != 0 {
		t.Errorf("stored %d chunks, want 0 on embed failure", store.Len())
	}
}
