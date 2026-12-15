package telegram

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	service *ChatService
}

func NewHandler(service *ChatService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /telegram/chats", h.handleGetChats)
}

func (h *Handler) handleGetChats(w http.ResponseWriter, r *http.Request) {
	chats, err := h.service.ListConnectedChats(r.Context())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(chats)
}
