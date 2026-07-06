package openai

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/orhan17/rag-service/internal/ports"
)

// LLMClient implements ports.LLMClient using the OpenAI chat completions stream.
type LLMClient struct {
	t     *transport
	model string
}

var _ ports.LLMClient = (*LLMClient)(nil)

func NewLLMClient(apiKey, model string, opts ...Option) *LLMClient {
	return &LLMClient{t: newTransport(apiKey, opts), model: model}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type chatStreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

// Stream returns answer tokens. Setup failures are returned immediately;
// mid-stream failures arrive as a StreamToken with a non-nil Err.
func (c *LLMClient) Stream(ctx context.Context, prompt string) (<-chan ports.StreamToken, error) {
	payload := chatRequest{
		Model:    c.model,
		Messages: []chatMessage{{Role: "user", Content: prompt}},
		Stream:   true,
	}
	req, err := c.t.newRequest(ctx, "/chat/completions", payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.t.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chat request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		return nil, apiError(resp)
	}

	out := make(chan ports.StreamToken)
	go func() {
		defer close(out)
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			data, ok := strings.CutPrefix(line, "data: ")
			if !ok || data == "" {
				continue
			}
			if data == "[DONE]" {
				return
			}
			var chunk chatStreamChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				send(ctx, out, ports.StreamToken{Err: fmt.Errorf("decode stream chunk: %w", err)})
				return
			}
			for _, ch := range chunk.Choices {
				if ch.Delta.Content == "" {
					continue
				}
				if !send(ctx, out, ports.StreamToken{Text: ch.Delta.Content}) {
					return
				}
			}
		}
		if err := scanner.Err(); err != nil {
			send(ctx, out, ports.StreamToken{Err: fmt.Errorf("read stream: %w", err)})
		}
	}()
	return out, nil
}

// send delivers tok unless ctx is cancelled first, reporting whether it landed.
func send(ctx context.Context, out chan<- ports.StreamToken, tok ports.StreamToken) bool {
	select {
	case <-ctx.Done():
		return false
	case out <- tok:
		return true
	}
}
