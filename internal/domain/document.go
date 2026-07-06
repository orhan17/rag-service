package domain

// Document is a unit of source text to be ingested.
type Document struct {
	ID   string
	Text string
}

// Chunk is a contiguous slice of a Document's text. Text is the exact original
// substring spanned by the chunk's [StartToken, EndToken) tokens.
type Chunk struct {
	DocumentID string
	Index      int
	Text       string
	StartToken int
	EndToken   int
}
