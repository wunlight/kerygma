package telegram

import "net/http"

type Module struct {
	handler *Handler
}

func NewModule(botToken string) *Module {
	client := newTelegramClient(botToken)
	service := NewChatService(client)
	handler := NewHandler(service)
	return &Module{handler: handler}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	m.handler.RegisterRoutes(mux)
}