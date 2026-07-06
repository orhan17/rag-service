package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/orhan17/rag-service/internal/ports"
)

// Embedder implements ports.Embedder using the OpenAI embeddings endpoint.
type Embedder struct {
	t     *transport
	model string
}

var _ ports.Embedder = (*Embedder)(nil)

func NewEmbedder(apiKey, model string, opts ...Option) *Embedder {
	return &Embedder{t: newTransport(apiKey, opts), model: model}
}

type embedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embedResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// Embed returns one embedding per input text, in the same order.
func (e *Embedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	req, err := e.t.newRequest(ctx, "/embeddings", embedRequest{Model: e.model, Input: texts})
	if err != nil {
		return nil, err
	}
	resp, err := e.t.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embeddings request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, apiError(resp)
	}

	var decoded embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode embeddings: %w", err)
	}
	if len(decoded.Data) != len(texts) {
		return nil, fmt.Errorf("openai: got %d embeddings for %d inputs", len(decoded.Data), len(texts))
	}

	out := make([][]float32, len(texts))
	for _, d := range decoded.Data {
		if d.Index < 0 || d.Index >= len(out) {
			return nil, fmt.Errorf("openai: embedding index %d out of range", d.Index)
		}
		out[d.Index] = d.Embedding
	}
	return out, nil
}
