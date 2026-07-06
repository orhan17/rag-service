// Package redis implements the EmbeddingCache outbound port against Redis.
package redis

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/orhan17/rag-service/internal/ports"
)

const keyPrefix = "emb:"

// EmbeddingCache stores embeddings in Redis as little-endian float32 bytes.
type EmbeddingCache struct {
	client redis.UniversalClient
	ttl    time.Duration
}

var _ ports.EmbeddingCache = (*EmbeddingCache)(nil)

// NewEmbeddingCache returns a cache backed by client; ttl <= 0 never expires.
func NewEmbeddingCache(client redis.UniversalClient, ttl time.Duration) *EmbeddingCache {
	return &EmbeddingCache{client: client, ttl: ttl}
}

// Get returns the cached embedding for key; a miss is (nil, false, nil).
func (c *EmbeddingCache) Get(ctx context.Context, key string) ([]float32, bool, error) {
	b, err := c.client.Get(ctx, keyPrefix+key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("redis get: %w", err)
	}
	emb, err := decode(b)
	if err != nil {
		return nil, false, err
	}
	return emb, true, nil
}

// Set stores an embedding for key with the configured TTL.
func (c *EmbeddingCache) Set(ctx context.Context, key string, embedding []float32) error {
	if err := c.client.Set(ctx, keyPrefix+key, encode(embedding), c.ttl).Err(); err != nil {
		return fmt.Errorf("redis set: %w", err)
	}
	return nil
}

func encode(v []float32) []byte {
	b := make([]byte, 4*len(v))
	for i, f := range v {
		binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(f))
	}
	return b
}

func decode(b []byte) ([]float32, error) {
	if len(b)%4 != 0 {
		return nil, fmt.Errorf("redis: corrupt embedding, %d bytes", len(b))
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return v, nil
}
