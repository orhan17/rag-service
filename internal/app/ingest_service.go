package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

// IngestService chunks a document, embeds each chunk (cache first), and stores it.
type IngestService struct {
	embedder ports.Embedder
	cache    ports.EmbeddingCache
	store    ports.VectorStore
	model    string
	chunkCfg domain.ChunkConfig
	newID    func() string
}

var _ ports.IngestUseCase = (*IngestService)(nil)

// NewIngestService wires the pipeline. model is folded into every cache key so a
// model change invalidates the cache. newID (nil = random hex) names ID-less docs.
func NewIngestService(
	embedder ports.Embedder,
	cache ports.EmbeddingCache,
	store ports.VectorStore,
	model string,
	chunkCfg domain.ChunkConfig,
	newID func() string,
) *IngestService {
	if newID == nil {
		newID = randomID
	}
	return &IngestService{
		embedder: embedder,
		cache:    cache,
		store:    store,
		model:    model,
		chunkCfg: chunkCfg,
		newID:    newID,
	}
}

// Ingest resolves an embedding per chunk (cache hit or one batched embed of the
// misses), stores them, and reports the document ID and chunk count.
func (s *IngestService) Ingest(ctx context.Context, doc domain.Document) (ports.IngestResult, error) {
	if doc.ID == "" {
		doc.ID = s.newID()
	}

	chunks, err := domain.ChunkDocument(doc, s.chunkCfg)
	if err != nil {
		return ports.IngestResult{}, fmt.Errorf("chunk document: %w", err)
	}
	if len(chunks) == 0 {
		return ports.IngestResult{}, domain.ErrEmptyDocument
	}

	embeddings := make([][]float32, len(chunks))
	keys := make([]string, len(chunks))

	var missIdx []int
	var missTexts []string
	for i, c := range chunks {
		keys[i] = cacheKey(s.model, c.Text)
		emb, ok, err := s.cache.Get(ctx, keys[i])
		if err != nil {
			return ports.IngestResult{}, fmt.Errorf("cache get: %w", err)
		}
		if ok {
			embeddings[i] = emb
			continue
		}
		missIdx = append(missIdx, i)
		missTexts = append(missTexts, c.Text)
	}

	if len(missTexts) > 0 {
		fresh, err := s.embedder.Embed(ctx, missTexts)
		if err != nil {
			return ports.IngestResult{}, fmt.Errorf("embed chunks: %w", err)
		}
		if len(fresh) != len(missTexts) {
			return ports.IngestResult{}, fmt.Errorf("embedder returned %d vectors for %d texts", len(fresh), len(missTexts))
		}
		for j, idx := range missIdx {
			embeddings[idx] = fresh[j]
			if err := s.cache.Set(ctx, keys[idx], fresh[j]); err != nil {
				return ports.IngestResult{}, fmt.Errorf("cache set: %w", err)
			}
		}
	}

	if err := s.store.Upsert(ctx, chunks, embeddings); err != nil {
		return ports.IngestResult{}, fmt.Errorf("store upsert: %w", err)
	}

	return ports.IngestResult{DocumentID: doc.ID, ChunkCount: len(chunks)}, nil
}

// cacheKey hashes model + normalized text so a model change invalidates entries.
func cacheKey(model, text string) string {
	sum := sha256.Sum256([]byte(model + "\x00" + normalize(text)))
	return hex.EncodeToString(sum[:])
}

func normalize(text string) string {
	return strings.TrimSpace(text)
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
