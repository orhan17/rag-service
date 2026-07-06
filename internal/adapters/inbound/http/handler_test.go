package http

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/orhan17/rag-service/internal/adapters/outbound/mock"
	"github.com/orhan17/rag-service/internal/app"
	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

type fixture struct {
	ts    *httptest.Server
	store *mock.VectorStore
	llm   *mock.LLMClient
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	emb := &mock.Embedder{}
	cache := mock.NewEmbeddingCache()
	store := &mock.VectorStore{}
	llm := &mock.LLMClient{Tokens: []string{"Hello", ", world"}}

	ingest := app.NewIngestService(emb, cache, store, "test-model",
		domain.ChunkConfig{Size: 2, Overlap: 0}, func() string { return "doc-test" })
	search := app.NewSearchService(emb, store)
	ask := app.NewAskService(search, llm)

	ts := httptest.NewServer(NewServer(ingest, search, ask).Handler())
	t.Cleanup(ts.Close)
	return &fixture{ts: ts, store: store, llm: llm}
}

func post(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

func TestIngest(t *testing.T) {
	f := newFixture(t)

	resp := post(t, f.ts.URL+"/documents", ingestRequest{Text: "alpha beta gamma delta"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", resp.StatusCode)
	}
	var got ingestResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.DocumentID != "doc-test" || got.ChunkCount != 2 {
		t.Errorf("response = %+v, want doc-test/2 chunks", got)
	}
	if f.store.Len() != 2 {
		t.Errorf("stored %d chunks, want 2", f.store.Len())
	}
}

func TestIngest_EmptyDocument(t *testing.T) {
	f := newFixture(t)
	resp := post(t, f.ts.URL+"/documents", ingestRequest{Text: "   "})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestSearch(t *testing.T) {
	f := newFixture(t)
	post(t, f.ts.URL+"/documents", ingestRequest{Text: "alpha beta gamma delta"}).Body.Close()

	resp := post(t, f.ts.URL+"/search", searchRequest{Query: "alpha beta", TopK: 2})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var got searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got.Results) == 0 {
		t.Fatal("expected at least one result")
	}
}

func TestSearch_EmptyQuery(t *testing.T) {
	f := newFixture(t)
	resp := post(t, f.ts.URL+"/search", searchRequest{Query: "  ", TopK: 3})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestInvalidJSON(t *testing.T) {
	f := newFixture(t)
	resp, err := http.Post(f.ts.URL+"/documents", "application/json", strings.NewReader("{not json"))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestAsk_StreamsSSE(t *testing.T) {
	f := newFixture(t)

	resp := post(t, f.ts.URL+"/ask", askRequest{Question: "hi there", TopK: 3})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	text := string(body)
	for _, want := range []string{"data: Hello", "data: , world", "data: [DONE]"} {
		if !strings.Contains(text, want) {
			t.Errorf("SSE body missing %q\ngot:\n%s", want, text)
		}
	}
}

func TestAsk_ClientDisconnectCancels(t *testing.T) {
	f := newFixture(t)

	cancelled := make(chan struct{})
	f.llm.StreamFunc = func(ctx context.Context, _ string) (<-chan ports.StreamToken, error) {
		ch := make(chan ports.StreamToken)
		go func() {
			defer close(ch)
			select {
			case ch <- ports.StreamToken{Text: "first"}:
			case <-ctx.Done():
				return
			}
			<-ctx.Done()
			close(cancelled)
		}()
		return ch, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	b, _ := json.Marshal(askRequest{Question: "hi", TopK: 1})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, f.ts.URL+"/ask", bytes.NewReader(b))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read stream: %v", err)
		}
		if strings.Contains(line, "first") {
			break
		}
	}
	cancel()

	select {
	case <-cancelled:
	case <-time.After(2 * time.Second):
		t.Fatal("LLM stream was not cancelled after client disconnect")
	}
}
