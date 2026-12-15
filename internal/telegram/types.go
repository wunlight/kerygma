package telegram

import "context"

type Chat struct {
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	FirstName string `json:"first_name,omitempty"`
}

type User struct {
	ID           int64  `json:"id"`
	IsBot        bool   `json:"is_bot"`
	FirstName    string `json:"first_name"`
	LanguageCode string `json:"language_code,omitempty"`
}

type Message struct {
	MessageID int64  `json:"message_id"`
	From      User   `json:"from"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text,omitempty"`
}

type Update struct {
	UpdateID int64   `json:"update_id"`
	Message  Message `json:"message"`
}

type Repository interface {
	FetchChats(ctx context.Context) ([]Chat, error)
	SendMessage(ctx context.Context, chatID int64, text string) error
}

type telegramResponse struct {
	Ok          bool     `json:"ok"`
	Description string   `json:"description,omitempty"`
	Result      []Update `json:"result"`
}

type sendNotificationRequest struct {
	ChatID int64  `json:"chat_id"`
	Text   string `json:"text"`
}

type broadcastNotificationRequest struct {
	Text string `json:"text"`
}
