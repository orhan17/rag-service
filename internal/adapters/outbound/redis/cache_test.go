package redis

import (
	"math"
	"testing"
)

func TestEncodeDecode_RoundTrip(t *testing.T) {
	in := []float32{0, 1, -1, 3.14159, math.MaxFloat32, math.SmallestNonzeroFloat32}
	out, err := decode(encode(in))
	if err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(out) != len(in) {
		t.Fatalf("len = %d, want %d", len(out), len(in))
	}
	for i := range in {
		if out[i] != in[i] {
			t.Errorf("out[%d] = %v, want %v", i, out[i], in[i])
		}
	}
}

func TestDecode_CorruptLength(t *testing.T) {
	if _, err := decode([]byte{1, 2, 3}); err == nil {
		t.Fatal("expected error for non-multiple-of-4 length")
	}
}
