package http

import (
	"encoding/json"
	"net/http"

	"github.com/orhan17/rag-service/internal/domain"
)

type ingestRequest struct {
	ID   string `json:"id,omitempty"`
	Text string `json:"text"`
}

type ingestResponse struct {
	DocumentID string `json:"document_id"`
	ChunkCount int    `json:"chunk_count"`
}

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	var req ingestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	res, err := s.ingest.Ingest(r.Context(), domain.Document{ID: req.ID, Text: req.Text})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ingestResponse{DocumentID: res.DocumentID, ChunkCount: res.ChunkCount})
}
