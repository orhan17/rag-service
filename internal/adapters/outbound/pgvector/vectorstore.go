// Package pgvector implements the VectorStore port over Postgres/pgvector using
// cosine distance and an HNSW index.
package pgvector

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

// VectorStore stores chunk embeddings in Postgres/pgvector.
type VectorStore struct {
	pool *pgxpool.Pool
}

var _ ports.VectorStore = (*VectorStore)(nil)

func NewVectorStore(pool *pgxpool.Pool) *VectorStore {
	return &VectorStore{pool: pool}
}

const upsertSQL = `
INSERT INTO chunks (document_id, chunk_index, content, embedding)
VALUES ($1, $2, $3, $4::vector)
ON CONFLICT (document_id, chunk_index)
DO UPDATE SET content = EXCLUDED.content, embedding = EXCLUDED.embedding`

// Upsert stores each chunk with its embedding, replacing any existing row.
func (s *VectorStore) Upsert(ctx context.Context, chunks []domain.Chunk, embeddings [][]float32) error {
	if len(chunks) != len(embeddings) {
		return fmt.Errorf("pgvector: %d chunks but %d embeddings", len(chunks), len(embeddings))
	}
	if len(chunks) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for i, c := range chunks {
		batch.Queue(upsertSQL, c.DocumentID, c.Index, c.Text, vectorLiteral(embeddings[i]))
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range chunks {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("pgvector upsert: %w", err)
		}
	}
	return nil
}

const searchSQL = `
SELECT document_id, chunk_index, content, 1 - (embedding <=> $1::vector) AS score
FROM chunks
ORDER BY embedding <=> $1::vector
LIMIT $2`

// Search returns the topK chunks by cosine similarity (Score = 1 - distance).
func (s *VectorStore) Search(ctx context.Context, embedding []float32, topK int) ([]domain.SearchResult, error) {
	rows, err := s.pool.Query(ctx, searchSQL, vectorLiteral(embedding), topK)
	if err != nil {
		return nil, fmt.Errorf("pgvector search: %w", err)
	}
	defer rows.Close()

	var results []domain.SearchResult
	for rows.Next() {
		var (
			docID   string
			idx     int
			content string
			score   float32
		)
		if err := rows.Scan(&docID, &idx, &content, &score); err != nil {
			return nil, fmt.Errorf("pgvector scan: %w", err)
		}
		results = append(results, domain.SearchResult{
			Chunk: domain.Chunk{DocumentID: docID, Index: idx, Text: content},
			Score: score,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("pgvector rows: %w", err)
	}
	return results, nil
}

// vectorLiteral formats an embedding as a pgvector text literal, e.g. "[1,0.5]".
func vectorLiteral(v []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, f := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(f), 'g', -1, 32))
	}
	b.WriteByte(']')
	return b.String()
}
