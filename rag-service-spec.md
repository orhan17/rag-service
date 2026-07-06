# Semantic Search / RAG Service — Go + pgvector Showcase

A Go microservice that ingests documents, chunks them, generates embeddings,
and serves semantic search + a streaming RAG answer endpoint. Built to prove the
AI/LLM line of your resume with real, defensible code — the differentiator that
sets you apart from generic backend candidates.

**Goal:** a repo that backs *"RAG pipelines, pgvector, OpenAI embeddings,
semantic search, chunking, SSE streaming, Redis embedding cache"* — every
external dependency sits behind a port, so the architecture story is as strong
as the AI story.

---

## What it does (scope)

- `POST /documents` — ingest a document: chunk it, embed each chunk, store
  vectors in pgvector. Returns document id + chunk count.
- `POST /search` — semantic search: embed the query, run vector similarity in
  pgvector, return top-k chunks with scores.
- `POST /ask` — RAG: retrieve top-k chunks, build a grounded prompt, stream the
  LLM answer back over **Server-Sent Events (SSE)**.
- `GET /healthz` — liveness.

**Out of scope** (stay focused): auth, a UI, multi-tenant isolation, document
formats beyond plain text/markdown. The pipeline is the point.

---

## Why every external service is a port

The whole value of this repo (beyond AI) is that OpenAI, pgvector, and Redis are
**swappable dependencies behind interfaces**, not hardcoded calls. That's the
senior signal.

```
rag-service/
├── cmd/
│   └── api/
│       └── main.go                 # wiring: build adapters, inject, start server
├── internal/
│   ├── domain/                     # pure: no OpenAI, no SQL, no Redis
│   │   ├── document.go             # Document, Chunk value objects
│   │   ├── chunking.go             # chunking strategy (token-aware, overlap)
│   │   └── errors.go
│   ├── app/                        # use cases orchestrating the ports
│   │   ├── ingest_service.go       # chunk → embed (cached) → store
│   │   ├── search_service.go       # embed query → vector search → rank
│   │   └── ask_service.go          # retrieve → build prompt → stream answer
│   ├── ports/
│   │   ├── inbound.go              # IngestUseCase, SearchUseCase, AskUseCase
│   │   └── outbound.go             # Embedder, VectorStore, EmbeddingCache, LLMClient
│   └── adapters/
│       ├── inbound/http/           # handlers (incl. SSE for /ask)
│       └── outbound/
│           ├── openai/             # Embedder + LLMClient (OpenAI)
│           ├── pgvector/           # VectorStore (Postgres + pgvector)
│           ├── redis/              # EmbeddingCache
│           └── mock/               # in-memory Embedder/VectorStore/LLM for tests
├── migrations/                     # pgvector extension + tables + index
├── CLAUDE.md
├── README.md
├── Makefile
├── Dockerfile
├── docker-compose.yml              # app + postgres(pgvector) + redis
└── go.mod
```

**Key move:** `Embedder`, `VectorStore`, `EmbeddingCache`, `LLMClient` are
interfaces in `ports`. The whole app runs in tests with mock adapters — no API
key, no DB needed. Real adapters plug in only in `main.go`.

---

## Features mapped to resume bullets

| Feature to build | Resume bullet it proves |
|---|---|
| Chunking with token-aware sizing + overlap in the domain | *"chunking strategies"* |
| `Embedder` port + OpenAI adapter | *"OpenAI Embeddings API"* |
| pgvector store, similarity search, ivfflat/hnsw index | *"pgvector, semantic search"* |
| Redis cache keyed by content hash, skip re-embedding | *"Redis embedding cache, token optimization"* |
| `/ask` streams the answer over SSE | *"Server-Sent Events (SSE)"* |
| Grounded prompt from retrieved chunks | *"RAG pipelines"* |
| JSON-schema validation on structured LLM output (optional endpoint) | *"LLM output validation (JSON schema + retry logic)"* |
| Everything behind ports, mock adapters in tests | *"Hexagonal / dependency inversion"* + Go |

---

## The parts interviewers dig into (be ready)

**Chunking** — why fixed-size-with-overlap vs sentence/semantic chunking; why
overlap (context continuity across boundaries); how chunk size interacts with
the embedding model's token limit and retrieval quality.

**Embedding cache** — key = hash of (model + normalized chunk text). Why cache
(cost + latency); invalidation when the model version changes (include model in
the key); what you don't cache (queries, usually).

**pgvector** — cosine vs L2 distance and why cosine for normalized embeddings;
`ivfflat` vs `hnsw` index (build time vs query speed vs recall); why you need an
index at all (sequential scan doesn't scale); `lists`/`probes` tuning.

**SSE** — why SSE over WebSockets here (one-way stream, simpler, HTTP-native);
flushing per token; handling client disconnect via `context` cancellation.

**Retrieval quality** — top-k choice, score threshold to drop weak matches,
what happens when nothing relevant is found (don't hallucinate — say so).

---

## Testing plan

- **Domain** — chunking: table-driven tests (short text, long text, overlap
  boundaries, empty input).
- **App** — `IngestService`/`SearchService`/`AskService` with mock Embedder +
  mock VectorStore + mock Cache. Assert: cache hit skips the embedder; search
  returns ranked results; ask builds a grounded prompt from retrieved chunks.
- **Adapters** — pgvector adapter against a real Postgres+pgvector via
  docker-compose (integration test, tagged `//go:build integration`).
- No live OpenAI calls in tests — always the mock Embedder/LLM.

---

## README plan

1. One-line what + why (semantic search + RAG, production-shaped).
2. **Pipeline diagram** (Mermaid): ingest path (chunk → cache → embed → store)
   and query path (embed → vector search → prompt → stream).
3. **Design decisions & trade-offs** — chunking choice, cache key design,
   cosine + index choice, SSE over WebSockets, ports for every external service.
   *This is the senior signal.*
4. How to run: `docker compose up` (app + pgvector + redis), env for OpenAI key.
5. Example: ingest a doc, search it, ask a question (show the SSE stream).

---

## Claude Code prompts (run in order, review each)

**0. Setup**
> Initialize a Go 1.22+ module `github.com/USERNAME/rag-service`. Read CLAUDE.md
> and follow it exactly. Create the folder skeleton (empty packages), Makefile
> (run/test/lint), .gitignore, go.mod, and a docker-compose.yml with the app,
> Postgres+pgvector, and Redis. No logic yet. Stop.

**1. Domain (chunking)**
> Build `internal/domain`: `Document` and `Chunk` value objects, and a
> token-aware chunking function with configurable size and overlap. Add
> table-driven tests (short/long/overlap-boundary/empty). No embeddings, DB, or
> HTTP. Stop for review.

**2. Ports**
> Define ports in `internal/ports`: inbound (IngestUseCase, SearchUseCase,
> AskUseCase) and outbound (Embedder, VectorStore, EmbeddingCache, LLMClient).
> Interfaces only, context as first arg. Stop.

**3. App layer**
> Implement `internal/app`. IngestService: chunk → for each chunk check
> EmbeddingCache (key = hash of model+text), embed on miss, store in VectorStore.
> SearchService: embed query → VectorStore similarity search → return ranked
> chunks. AskService: retrieve top-k → build a grounded prompt → return a stream
> from LLMClient. Unit-test all three with mock adapters; assert cache-hit skips
> the Embedder. Stop.

**4. Outbound adapters**
> Build outbound adapters: OpenAI Embedder + LLMClient, pgvector VectorStore
> (with migrations creating the extension, table, and an ivfflat/hnsw index,
> cosine distance), Redis EmbeddingCache, and in-memory mock adapters for tests.
> Stop.

**5. HTTP + SSE + wiring**
> Build `internal/adapters/inbound/http`: POST /documents, POST /search, and
> POST /ask streaming over SSE (flush per token, cancel on client disconnect via
> context). Wire everything in cmd/api/main.go. Add httptest handler tests using
> the mock adapters. Stop.

**6. Polish**
> Run `go test ./... -race` and `golangci-lint run`, fix everything. Remove
> redundant/narrating comments (keep godoc on exported identifiers + short "why"
> notes only). Write the README (Mermaid pipeline diagram, design decisions &
> trade-offs, how to run, example ingest/search/ask). Stage into logical commits
> by layer with conventional messages.

Replace `USERNAME` with your GitHub handle. Keep "Stop" in each — review between
layers so you own every line for interviews.