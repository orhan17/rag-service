// Package http adapts HTTP requests to the inbound use-case ports, including SSE
// streaming for /ask. Handlers translate HTTP to ports and back; they hold no
// pipeline logic.
package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/orhan17/rag-service/internal/domain"
	"github.com/orhan17/rag-service/internal/ports"
)

const defaultTopK = 5

// Server routes HTTP requests to the inbound use cases.
type Server struct {
	ingest ports.IngestUseCase
	search ports.SearchUseCase
	ask    ports.AskUseCase
}

func NewServer(ingest ports.IngestUseCase, search ports.SearchUseCase, ask ports.AskUseCase) *Server {
	return &Server{ingest: ingest, search: search, ask: ask}
}

// Handler returns the router for all endpoints.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /documents", s.handleIngest)
	mux.HandleFunc("POST /search", s.handleSearch)
	mux.HandleFunc("POST /ask", s.handleAsk)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, statusFor(err), map[string]string{"error": err.Error()})
}

// statusFor maps domain validation errors to 400 and everything else to 500.
func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrEmptyQuery),
		errors.Is(err, domain.ErrInvalidTopK),
		errors.Is(err, domain.ErrEmptyDocument),
		errors.Is(err, domain.ErrInvalidChunkConfig):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
