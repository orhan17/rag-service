// Command api is the composition root: it reads config, constructs the concrete
// adapters, wires them into the use cases, and starts the HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	httpapi "github.com/orhan17/rag-service/internal/adapters/inbound/http"
	"github.com/orhan17/rag-service/internal/adapters/outbound/openai"
	"github.com/orhan17/rag-service/internal/adapters/outbound/pgvector"
	rediscache "github.com/orhan17/rag-service/internal/adapters/outbound/redis"
	"github.com/orhan17/rag-service/internal/app"
	"github.com/orhan17/rag-service/internal/domain"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

type config struct {
	httpAddr       string
	openAIKey      string
	embeddingModel string
	chatModel      string
	databaseDSN    string
	redisAddr      string
	chunkSize      int
	chunkOverlap   int
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.databaseDSN)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()
	if err := pgvector.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	rdb := goredis.NewClient(&goredis.Options{Addr: cfg.redisAddr})
	defer func() { _ = rdb.Close() }()

	embedder := openai.NewEmbedder(cfg.openAIKey, cfg.embeddingModel)
	llm := openai.NewLLMClient(cfg.openAIKey, cfg.chatModel)
	store := pgvector.NewVectorStore(pool)
	cache := rediscache.NewEmbeddingCache(rdb, 0)

	chunkCfg := domain.ChunkConfig{Size: cfg.chunkSize, Overlap: cfg.chunkOverlap}
	ingest := app.NewIngestService(embedder, cache, store, cfg.embeddingModel, chunkCfg, nil)
	search := app.NewSearchService(embedder, store)
	ask := app.NewAskService(search, llm)

	// No WriteTimeout: it would abort long-lived SSE responses on /ask.
	srv := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           httpapi.NewServer(ingest, search, ask).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.httpAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errCh:
		return err
	case <-stop:
		log.Println("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func loadConfig() (config, error) {
	cfg := config{
		httpAddr:       getenv("HTTP_ADDR", ":8080"),
		openAIKey:      os.Getenv("OPENAI_API_KEY"),
		embeddingModel: getenv("EMBEDDING_MODEL", "text-embedding-3-small"),
		chatModel:      getenv("CHAT_MODEL", "gpt-4o-mini"),
		databaseDSN:    os.Getenv("DATABASE_DSN"),
		redisAddr:      os.Getenv("REDIS_ADDR"),
	}

	var err error
	if cfg.chunkSize, err = atoiEnv("CHUNK_SIZE", 512); err != nil {
		return cfg, err
	}
	if cfg.chunkOverlap, err = atoiEnv("CHUNK_OVERLAP", 64); err != nil {
		return cfg, err
	}

	var missing []string
	if cfg.openAIKey == "" {
		missing = append(missing, "OPENAI_API_KEY")
	}
	if cfg.databaseDSN == "" {
		missing = append(missing, "DATABASE_DSN")
	}
	if cfg.redisAddr == "" {
		missing = append(missing, "REDIS_ADDR")
	}
	if len(missing) > 0 {
		return cfg, fmt.Errorf("missing required env: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func atoiEnv(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("env %s: %w", key, err)
	}
	return n, nil
}
