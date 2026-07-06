//go:build integration

package pgvector

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/orhan17/rag-service/internal/domain"
)

func TestVectorStore_Integration(t *testing.T) {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		t.Skip("DATABASE_DSN not set")
	}
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE chunks"); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	store := NewVectorStore(pool)

	dims := 1536
	x := make([]float32, dims)
	y := make([]float32, dims)
	x[0] = 1
	y[1] = 1

	chunks := []domain.Chunk{
		{DocumentID: "doc", Index: 0, Text: "x axis"},
		{DocumentID: "doc", Index: 1, Text: "y axis"},
	}
	if err := store.Upsert(ctx, chunks, [][]float32{x, y}); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	if err := store.Upsert(ctx, chunks[:1], [][]float32{x}); err != nil {
		t.Fatalf("re-upsert: %v", err)
	}

	results, err := store.Search(ctx, x, 2)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Chunk.Text != "x axis" {
		t.Errorf("top result = %q, want %q", results[0].Chunk.Text, "x axis")
	}
	if results[0].Score < results[1].Score {
		t.Errorf("results not sorted by descending score")
	}
}
