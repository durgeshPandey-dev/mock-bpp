// Package handler provides HTTP request handlers for each Beckn BPP action.
package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/beckn-one/mock-bpp/internal/callback"
	"github.com/beckn-one/mock-bpp/internal/model"
)

// Handler holds the callback sender used by all action endpoints.
type Handler struct {
	sender *callback.Sender
}

// New creates a new Handler.
func New(sender *callback.Sender) *Handler {
	return &Handler{sender: sender}
}

// RegisterRoutes registers all BPP receiver endpoints on mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", h.health)
	for _, action := range []string{
		"discover", "search",
		"select", "init", "confirm",
		"status", "track",
		"cancel", "update",
		"rating", "support",
	} {
		a := action // capture
		mux.HandleFunc("/"+a, loggingMiddleware(func(w http.ResponseWriter, r *http.Request) {
			h.handleAction(w, r, a)
		}))
	}
}

// handleAction is the shared handler for every BPP receiver endpoint.
func (h *Handler) handleAction(w http.ResponseWriter, r *http.Request, action string) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var req model.BecknRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendNACK(w, "BAD_REQUEST", "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("[%s] received transaction_id=%s bap_id=%s",
		strings.ToUpper(action), req.Context.TransactionId, req.Context.BapId)

	// Synchronous ACK
	sendACK(w)

	// Async on_* callback
	h.sender.SendAsync(action, req)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "mock-bpp-dynamic",
	})
}

func sendACK(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(model.AckResponse{
		Message: model.AckMessage{
			Ack: model.AckStatus{Status: "ACK"},
		},
	})
}

func sendNACK(w http.ResponseWriter, code, message string, status int) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(model.AckResponse{
		Message: model.AckMessage{
			Ack:   model.AckStatus{Status: "NACK"},
			Error: &model.AckError{Code: code, Message: message},
		},
	})
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		log.Printf("[http] %s %s %v", r.Method, r.URL.Path, time.Since(start))
	}
}
