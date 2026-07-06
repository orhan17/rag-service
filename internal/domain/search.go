package domain

// SearchResult is a retrieved chunk with its cosine similarity Score (higher is
// closer).
type SearchResult struct {
	Chunk Chunk
	Score float32
}
