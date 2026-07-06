package domain

import "errors"

var (
	ErrInvalidChunkConfig = errors.New("domain: invalid chunk config")

	ErrEmptyDocument = errors.New("domain: document has no content to ingest")

	ErrEmptyQuery = errors.New("domain: query is empty")

	ErrInvalidTopK = errors.New("domain: topK must be > 0")
)
