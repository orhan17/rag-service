// Package openai implements the Embedder and LLMClient ports over the OpenAI
// HTTP API using only the standard library.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultBaseURL = "https://api.openai.com/v1"

// transport carries the shared HTTP concerns for the OpenAI adapters.
type transport struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Option configures an adapter's transport.
type Option func(*transport)

// WithBaseURL overrides the API base URL (useful for a proxy or a test server).
func WithBaseURL(url string) Option {
	return func(t *transport) {
		if url != "" {
			t.baseURL = url
		}
	}
}

// WithHTTPClient sets the HTTP client used for requests.
func WithHTTPClient(c *http.Client) Option {
	return func(t *transport) {
		if c != nil {
			t.httpClient = c
		}
	}
}

func newTransport(apiKey string, opts []Option) *transport {
	t := &transport{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// newRequest builds an authenticated JSON POST request for path (e.g. "/embeddings").
func (t *transport) newRequest(ctx context.Context, path string, payload any) (*http.Request, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+t.apiKey)
	return req, nil
}

// apiError reads an error response body and returns a descriptive error.
func apiError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
	return fmt.Errorf("openai: status %d: %s", resp.StatusCode, bytes.TrimSpace(body))
}
