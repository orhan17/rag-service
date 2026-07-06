package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

// AskService retrieves context, builds a grounded prompt, and streams the answer.
type AskService struct {
	retriever ports.SearchUseCase
	llm       ports.LLMClient
}

var _ ports.AskUseCase = (*AskService)(nil)

func NewAskService(retriever ports.SearchUseCase, llm ports.LLMClient) *AskService {
	return &AskService{retriever: retriever, llm: llm}
}

// Ask retrieves the topK chunks, builds a grounded prompt, and streams the answer.
func (s *AskService) Ask(ctx context.Context, question string, topK int) (<-chan ports.StreamToken, error) {
	if strings.TrimSpace(question) == "" {
		return nil, domain.ErrEmptyQuery
	}
	if topK <= 0 {
		return nil, domain.ErrInvalidTopK
	}

	results, err := s.retriever.Search(ctx, question, topK)
	if err != nil {
		return nil, fmt.Errorf("retrieve context: %w", err)
	}

	prompt := buildGroundedPrompt(question, results)

	stream, err := s.llm.Stream(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("start llm stream: %w", err)
	}
	return stream, nil
}

// buildGroundedPrompt renders the instruction, numbered context, and question.
func buildGroundedPrompt(question string, results []domain.SearchResult) string {
	var b strings.Builder
	b.WriteString("You are a helpful assistant. Answer the question using ONLY the context below. ")
	b.WriteString("If the answer is not contained in the context, say you don't know.\n\n")

	b.WriteString("Context:\n")
	if len(results) == 0 {
		b.WriteString("(no relevant context found)\n")
	} else {
		for i, r := range results {
			fmt.Fprintf(&b, "[%d] %s\n", i+1, strings.TrimSpace(r.Chunk.Text))
		}
	}

	b.WriteString("\nQuestion: ")
	b.WriteString(question)
	b.WriteString("\nAnswer:")
	return b.String()
}
