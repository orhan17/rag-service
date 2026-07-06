package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type askRequest struct {
	Question string `json:"question"`
	TopK     int    `json:"top_k"`
}

// handleAsk streams a RAG answer over SSE, flushing per token. The request
// context is passed down, so a client disconnect cancels the LLM stream.
func (s *Server) handleAsk(w http.ResponseWriter, r *http.Request) {
	var req askRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if req.TopK <= 0 {
		req.TopK = defaultTopK
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming unsupported"})
		return
	}

	stream, err := s.ask.Ask(r.Context(), req.Question, req.TopK)
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	for tok := range stream {
		if tok.Err != nil {
			writeSSEEvent(w, "error", tok.Err.Error())
			flusher.Flush()
			return
		}
		writeSSEData(w, tok.Text)
		flusher.Flush()
	}
	writeSSEData(w, "[DONE]")
	flusher.Flush()
}

// writeSSEData emits one data: line per line of payload so embedded newlines
// keep the SSE framing valid.
func writeSSEData(w io.Writer, payload string) {
	for _, line := range strings.Split(payload, "\n") {
		fmt.Fprintf(w, "data: %s\n", line)
	}
	_, _ = io.WriteString(w, "\n")
}

func writeSSEEvent(w io.Writer, event, payload string) {
	fmt.Fprintf(w, "event: %s\n", event)
	writeSSEData(w, payload)
}
