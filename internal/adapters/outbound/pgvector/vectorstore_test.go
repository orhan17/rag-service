package pgvector

import "testing"

func TestVectorLiteral(t *testing.T) {
	tests := []struct {
		name string
		in   []float32
		want string
	}{
		{"empty", nil, "[]"},
		{"single", []float32{1}, "[1]"},
		{"multi", []float32{1, 0, 0.5}, "[1,0,0.5]"},
		{"negative", []float32{-1, 2}, "[-1,2]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vectorLiteral(tt.in); got != tt.want {
				t.Errorf("vectorLiteral(%v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
