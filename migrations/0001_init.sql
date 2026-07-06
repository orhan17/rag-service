-- Enable pgvector, create the chunks table, and index the embedding column.
-- Dimension 1536 matches OpenAI text-embedding-3-small; change it (and reindex)
-- if you switch embedding models.

CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS chunks (
    id          BIGSERIAL PRIMARY KEY,
    document_id TEXT        NOT NULL,
    chunk_index INT         NOT NULL,
    content     TEXT        NOT NULL,
    embedding   vector(1536) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (document_id, chunk_index)
);

-- HNSW with cosine ops: embeddings are normalized, so cosine distance (<=>) is
-- the right metric. An ANN index avoids a sequential scan as the table grows.
CREATE INDEX IF NOT EXISTS chunks_embedding_hnsw_idx
    ON chunks USING hnsw (embedding vector_cosine_ops);
