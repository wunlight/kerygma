package telegram

import (
	"context"
)

type ChatService struct {
	repo ChatRepository
}

func NewChatService(repo ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) ListConnectedChats(ctx context.Context) ([]Chat, error) {
	return s.repo.FetchConnectedChats(ctx)
}