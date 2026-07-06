package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/orhan17/rag-service/internal/adapters/outbound/mock"
	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

type stubRetriever struct {
	results  []domain.SearchResult
	err      error
	gotQuery string
	gotTopK  int
}

func (s *stubRetriever) Search(_ context.Context, query string, topK int) ([]domain.SearchResult, error) {
	s.gotQuery = query
	s.gotTopK = topK
	return s.results, s.err
}

func collect(t *testing.T, ch <-chan ports.StreamToken) (string, error) {
	t.Helper()
	var b strings.Builder
	for tok := range ch {
		if tok.Err != nil {
			return b.String(), tok.Err
		}
		b.WriteString(tok.Text)
	}
	return b.String(), nil
}

func TestAsk_StreamsAnswerFromGroundedPrompt(t *testing.T) {
	retriever := &stubRetriever{results: []domain.SearchResult{
		{Chunk: domain.Chunk{Text: "The capital of France is Paris."}, Score: 0.9},
		{Chunk: domain.Chunk{Text: "France is in Europe."}, Score: 0.7},
	}}
	llm := &mock.LLMClient{Tokens: []string{"Paris", " is", " the", " capital."}}
	svc := NewAskService(retriever, llm)

	ch, err := svc.Ask(context.Background(), "What is the capital of France?", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	answer, err := collect(t, ch)
	if err != nil {
		t.Fatalf("stream error: %v", err)
	}
	if answer != "Paris is the capital." {
		t.Errorf("answer = %q, want %q", answer, "Paris is the capital.")
	}

	if retriever.gotQuery != "What is the capital of France?" || retriever.gotTopK != 2 {
		t.Errorf("retriever got (%q, %d), want (question, 2)", retriever.gotQuery, retriever.gotTopK)
	}

	prompt := llm.LastPrompt()
	for _, want := range []string{
		"The capital of France is Paris.",
		"France is in Europe.",
		"What is the capital of France?",
		"ONLY the context",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q\nprompt:\n%s", want, prompt)
		}
	}
}

func TestAsk_Validation(t *testing.T) {
	svc := NewAskService(&stubRetriever{}, &mock.LLMClient{})

	if _, err := svc.Ask(context.Background(), "  ", 3); !errors.Is(err, domain.ErrEmptyQuery) {
		t.Errorf("empty question err = %v, want ErrEmptyQuery", err)
	}
	if _, err := svc.Ask(context.Background(), "q", 0); !errors.Is(err, domain.ErrInvalidTopK) {
		t.Errorf("zero topK err = %v, want ErrInvalidTopK", err)
	}
}

func TestAsk_RetrieveError_Propagates(t *testing.T) {
	retriever := &stubRetriever{err: errors.New("store down")}
	svc := NewAskService(retriever, &mock.LLMClient{})
	if _, err := svc.Ask(context.Background(), "q", 3); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestBuildGroundedPrompt_NoResults(t *testing.T) {
	prompt := buildGroundedPrompt("anything?", nil)
	if !strings.Contains(prompt, "(no relevant context found)") {
		t.Errorf("prompt missing empty-context marker:\n%s", prompt)
	}
	if !strings.Contains(prompt, "don't know") {
		t.Errorf("prompt missing don't-know instruction:\n%s", prompt)
	}
}
