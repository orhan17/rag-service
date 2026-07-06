package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestChunk(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		cfg        ChunkConfig
		wantErr    error
		wantChunks []Chunk
		wantCount  int
	}{
		{
			name:       "empty input yields no chunks",
			text:       "",
			cfg:        ChunkConfig{Size: 4, Overlap: 1},
			wantChunks: nil,
			wantCount:  0,
		},
		{
			name:       "whitespace-only input yields no chunks",
			text:       "   \n\t  ",
			cfg:        ChunkConfig{Size: 4, Overlap: 1},
			wantChunks: nil,
			wantCount:  0,
		},
		{
			name: "short text fits in a single chunk",
			text: "alpha beta gamma",
			cfg:  ChunkConfig{Size: 4, Overlap: 1},
			wantChunks: []Chunk{
				{DocumentID: "d", Index: 0, Text: "alpha beta gamma", StartToken: 0, EndToken: 3},
			},
		},
		{
			name: "long text splits with overlap",
			text: "t0 t1 t2 t3 t4 t5 t6 t7 t8 t9 t10 t11",
			cfg:  ChunkConfig{Size: 5, Overlap: 1},
			wantChunks: []Chunk{
				{DocumentID: "d", Index: 0, Text: "t0 t1 t2 t3 t4", StartToken: 0, EndToken: 5},
				{DocumentID: "d", Index: 1, Text: "t4 t5 t6 t7 t8", StartToken: 4, EndToken: 9},
				{DocumentID: "d", Index: 2, Text: "t8 t9 t10 t11", StartToken: 8, EndToken: 12},
			},
		},
		{
			name: "overlap boundary shares exactly overlap tokens",
			text: "a b c d e f g h i j",
			cfg:  ChunkConfig{Size: 4, Overlap: 2},
			wantChunks: []Chunk{
				{DocumentID: "d", Index: 0, Text: "a b c d", StartToken: 0, EndToken: 4},
				{DocumentID: "d", Index: 1, Text: "c d e f", StartToken: 2, EndToken: 6},
				{DocumentID: "d", Index: 2, Text: "e f g h", StartToken: 4, EndToken: 8},
				{DocumentID: "d", Index: 3, Text: "g h i j", StartToken: 6, EndToken: 10},
			},
		},
		{
			name: "text preserves original interior whitespace",
			text: "one\ttwo   three",
			cfg:  ChunkConfig{Size: 8, Overlap: 0},
			wantChunks: []Chunk{
				{DocumentID: "d", Index: 0, Text: "one\ttwo   three", StartToken: 0, EndToken: 3},
			},
		},
		{
			name:    "invalid size",
			text:    "a b c",
			cfg:     ChunkConfig{Size: 0, Overlap: 0},
			wantErr: ErrInvalidChunkConfig,
		},
		{
			name:    "negative overlap",
			text:    "a b c",
			cfg:     ChunkConfig{Size: 3, Overlap: -1},
			wantErr: ErrInvalidChunkConfig,
		},
		{
			name:    "overlap not less than size",
			text:    "a b c",
			cfg:     ChunkConfig{Size: 3, Overlap: 3},
			wantErr: ErrInvalidChunkConfig,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ChunkDocument(Document{ID: "d", Text: tt.text}, tt.cfg)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if got != nil {
					t.Fatalf("chunks = %v, want nil on error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantChunks != nil {
				if len(got) != len(tt.wantChunks) {
					t.Fatalf("got %d chunks, want %d: %+v", len(got), len(tt.wantChunks), got)
				}
				for i, want := range tt.wantChunks {
					if got[i] != want {
						t.Errorf("chunk[%d] = %+v, want %+v", i, got[i], want)
					}
				}
				return
			}
			if len(got) != tt.wantCount {
				t.Fatalf("got %d chunks, want %d", len(got), tt.wantCount)
			}
		})
	}
}

func TestChunkOverlapContinuity(t *testing.T) {
	const overlap = 3
	text := strings.Repeat("word ", 50)
	chunks, err := ChunkDocument(Document{ID: "d", Text: text}, ChunkConfig{Size: 10, Overlap: overlap})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(chunks) < 2 {
		t.Fatalf("expected multiple chunks, got %d", len(chunks))
	}
	for i := 1; i < len(chunks); i++ {
		prev, cur := chunks[i-1], chunks[i]
		shared := prev.EndToken - cur.StartToken
		if i < len(chunks)-1 && shared != overlap {
			t.Errorf("chunks[%d..%d] share %d tokens, want %d", i-1, i, shared, overlap)
		}
		if shared > overlap {
			t.Errorf("chunks[%d..%d] share %d tokens, want <= %d", i-1, i, shared, overlap)
		}
	}
}
