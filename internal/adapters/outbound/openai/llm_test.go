package openai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/orhan17/rag-service/internal/ports"
)

func streamServer(t *testing.T, lines []string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("response writer is not a flusher")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, line := range lines {
			fmt.Fprintf(w, "%s\n\n", line)
			flusher.Flush()
		}
	}))
}

func drain(ch <-chan ports.StreamToken) (string, error) {
	var b strings.Builder
	for tok := range ch {
		if tok.Err != nil {
			return b.String(), tok.Err
		}
		b.WriteString(tok.Text)
	}
	return b.String(), nil
}

func TestLLMClient_StreamsTokensInOrder(t *testing.T) {
	srv := streamServer(t, []string{
		`data: {"choices":[{"delta":{"role":"assistant"}}]}`,
		`data: {"choices":[{"delta":{"content":"Hello"}}]}`,
		`data: {"choices":[{"delta":{"content":", world"}}]}`,
		`data: [DONE]`,
		`data: {"choices":[{"delta":{"content":"IGNORED"}}]}`,
	})
	defer srv.Close()

	c := NewLLMClient("key", "model", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	ch, err := c.Stream(context.Background(), "hi")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := drain(ch)
	if err != nil {
		t.Fatalf("stream error: %v", err)
	}
	if got != "Hello, world" {
		t.Fatalf("answer = %q, want %q", got, "Hello, world")
	}
}

func TestLLMClient_ContextCancelStopsStream(t *testing.T) {
	srv := streamServer(t, []string{
		`data: {"choices":[{"delta":{"content":"one"}}]}`,
		`data: {"choices":[{"delta":{"content":"two"}}]}`,
	})
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	c := NewLLMClient("key", "model", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	ch, err := c.Stream(ctx, "hi")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	first, ok := <-ch
	if !ok || first.Text == "" {
		t.Fatalf("expected first token, got %+v (ok=%v)", first, ok)
	}
	cancel()
	for range ch { //nolint:revive // draining until close
	}
}

func TestLLMClient_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"bad"}`, http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewLLMClient("key", "model", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if _, err := c.Stream(context.Background(), "hi"); err == nil {
		t.Fatal("expected setup error on non-200 status")
	}
}
