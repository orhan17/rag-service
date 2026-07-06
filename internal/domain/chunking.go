package domain

import (
	"fmt"
	"unicode"
)

// TokenSpan is a half-open byte range [Start, End) into the source text.
type TokenSpan struct {
	Start int
	End   int
}

// TokenizeFunc splits text into token spans; injectable so a real BPE tokenizer
// can replace the default whitespace one without adding I/O to the domain.
type TokenizeFunc func(text string) []TokenSpan

// ChunkConfig configures chunking. Size and Overlap are counted in tokens.
type ChunkConfig struct {
	Size     int
	Overlap  int
	Tokenize TokenizeFunc
}

// ChunkDocument splits a Document into overlapping, token-aware chunks. It is
// pure and deterministic. A document with no tokens yields no chunks; an invalid
// config yields ErrInvalidChunkConfig.
func ChunkDocument(doc Document, cfg ChunkConfig) ([]Chunk, error) {
	if cfg.Size <= 0 {
		return nil, fmt.Errorf("%w: size must be > 0, got %d", ErrInvalidChunkConfig, cfg.Size)
	}
	if cfg.Overlap < 0 {
		return nil, fmt.Errorf("%w: overlap must be >= 0, got %d", ErrInvalidChunkConfig, cfg.Overlap)
	}
	if cfg.Overlap >= cfg.Size {
		return nil, fmt.Errorf("%w: overlap (%d) must be < size (%d)", ErrInvalidChunkConfig, cfg.Overlap, cfg.Size)
	}

	tokenize := cfg.Tokenize
	if tokenize == nil {
		tokenize = WhitespaceTokens
	}
	tokens := tokenize(doc.Text)
	if len(tokens) == 0 {
		return nil, nil
	}

	stride := cfg.Size - cfg.Overlap
	var chunks []Chunk
	for start := 0; start < len(tokens); start += stride {
		end := start + cfg.Size
		if end > len(tokens) {
			end = len(tokens)
		}
		chunks = append(chunks, Chunk{
			DocumentID: doc.ID,
			Index:      len(chunks),
			Text:       doc.Text[tokens[start].Start:tokens[end-1].End],
			StartToken: start,
			EndToken:   end,
		})
		if end == len(tokens) {
			break
		}
	}
	return chunks, nil
}

// WhitespaceTokens treats maximal runs of non-whitespace runes as tokens and
// records their byte offsets.
func WhitespaceTokens(text string) []TokenSpan {
	var spans []TokenSpan
	start := -1
	for i, r := range text {
		switch {
		case unicode.IsSpace(r):
			if start >= 0 {
				spans = append(spans, TokenSpan{Start: start, End: i})
				start = -1
			}
		default:
			if start < 0 {
				start = i
			}
		}
	}
	if start >= 0 {
		spans = append(spans, TokenSpan{Start: start, End: len(text)})
	}
	return spans
}
