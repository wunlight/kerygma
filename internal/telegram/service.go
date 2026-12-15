package telegram

import (
	"context"
	"fmt"
	"time"
)

const (
	batchSize      = 20
	batchDelay     = 3 * time.Second
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListChats(ctx context.Context) ([]Chat, error) {
	return s.repo.FetchChats(ctx)
}

func (s *Service) SendNotification(ctx context.Context, chatID int64, text string) error {
	return s.repo.SendMessage(ctx, chatID, text)
}

func (s *Service) BroadcastNotification(ctx context.Context, text string) error {
	chats, err := s.repo.FetchChats(ctx)
	if err != nil {
		return fmt.Errorf("fetch chats for broadcast: %w", err)
	}

	if len(chats) == 0 {
		return nil
	}

	for i := 0; i < len(chats); i += batchSize {
		end := i + batchSize
		if end > len(chats) {
			end = len(chats)
		}

		batch := chats[i:end]
		for _, chat := range batch {
			if err := s.repo.SendMessage(ctx, chat.ID, text); err != nil {
				return fmt.Errorf("send message to chat %d: %w", chat.ID, err)
			}
		}

		if end < len(chats) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(batchDelay):
			}
		}
	}

	return nil
}
