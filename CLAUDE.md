# CLAUDE.md — rag-service

Go microservice: ingest documents → chunk → embed → store in pgvector → serve
semantic search and a streaming RAG answer endpoint. Keep this file authoritative.

## Golden rule: every external service is a port

OpenAI, Postgres/pgvector, and Redis are external. They live **only** behind
interfaces in `internal/ports`, implemented in `internal/adapters/outbound`.

- `internal/domain` — pure. No OpenAI SDK, no SQL, no Redis, no HTTP. Stdlib only.
- `internal/app` — use cases. Imports `domain` and `ports` only.
- `internal/ports` — interfaces only: `Embedder`, `VectorStore`,
  `EmbeddingCache`, `LLMClient` (outbound) and the use-case interfaces (inbound).
- `internal/adapters` — implement ports. OpenAI, pgvector, Redis, and mock live here.
- `cmd/api/main.go` — the ONLY place that constructs concrete adapters and wires them.

If `app` or `domain` would import the OpenAI client, an SQL driver, or a Redis
client directly — stop. Add or use a port instead. The whole app must run in
tests with mock adapters and no network.

## Conventions

- Go 1.22+. Module: `github.com/orhan17/rag-service`.
- Context is the first argument on every port method and use case.
- Constructor injection (`NewXxx(...)`); no global state, no singletons.
- Errors wrapped with `%w`; sentinel domain errors in `domain/errors.go`.
- Config (API key, DB DSN, Redis addr, model name, chunk size) from env, read
  once in `main.go`, passed down — never read env deep in the code.

## Domain rules

- Chunking is pure and deterministic: configurable size + overlap, token-aware.
- No I/O in the domain. Embedding, storage, and LLM calls happen in `app` via ports.

## Embedding cache

- Cache key = hash of (`model` + normalized chunk text). Always include the model
  name so a model change invalidates naturally.
- Cache chunk embeddings, not queries.

## pgvector

- Cosine distance for normalized embeddings.
- Create an index (ivfflat or hnsw) in migrations — never rely on sequential scan.
- Migrations create the `vector` extension, the table, and the index.

## SSE (/ask)

- Stream tokens as they arrive; flush after each write.
- Respect client disconnect via `context` cancellation — stop the LLM stream.

## Testing

- Table-driven. Tests never call OpenAI or a real DB by default — use mock
  adapters. pgvector integration tests are tagged `//go:build integration`.
- Assert cache-hit path skips the Embedder.
- Run: `go test ./... -race`.

## Commands

- `make run`, `make test` (`-race`), `make lint` (`golangci-lint run`),
  `docker compose up` (app + pgvector + redis).

## Workflow

- Build incrementally: domain → ports → app → adapters → http/SSE → wiring → README.
- Pause after each layer for review. Small, conventional commits by layer.

## Do not

- Do not call OpenAI, SQL, or Redis from `domain` or `app`.
- Do not put pipeline logic in HTTP handlers — they translate HTTP ↔ ports only.
- Do not add auth or a UI. Do not hardcode the API key or DSN.
- Do not leave redundant/narrating comments — godoc on exported identifiers and
  short "why" notes only.