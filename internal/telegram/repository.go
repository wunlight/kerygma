package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type telegramClient struct {
	token      string
	httpClient *http.Client
	apiURL     string
}

func newTelegramClient(token string) *telegramClient {
	return &telegramClient{
		token:      token,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		apiURL:     "https://api.telegram.org",
	}
}

func (c *telegramClient) FetchChats(ctx context.Context) ([]Chat, error) {
	if c.token == "" {
		return nil, errors.New("TELEGRAM_BOT_TOKEN is empty")
	}

	reqURL := fmt.Sprintf("%s/bot%s/getUpdates", c.apiURL, c.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("hit telegram getUpdates: %w", err)
	}
	defer resp.Body.Close()

	var apiResp telegramResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decode getUpdates response: %w", err)
	}

	if !apiResp.Ok {
		return nil, fmt.Errorf("telegram api error: %s", apiResp.Description)
	}

	return extractUniqueChats(apiResp.Result), nil
}

func (c *telegramClient) SendMessage(ctx context.Context, chatID int64, text string) error {
	if c.token == "" {
		return errors.New("TELEGRAM_BOT_TOKEN is empty")
	}

	reqURL := fmt.Sprintf("%s/bot%s/sendMessage", c.apiURL, c.token)
	payload := map[string]any{
		"chat_id": chatID,
		"text":    text,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal sendMessage payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("hit telegram sendMessage: %w", err)
	}
	defer resp.Body.Close()

	var apiResp telegramResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return fmt.Errorf("decode sendMessage response: %w", err)
	}

	if !apiResp.Ok {
		return fmt.Errorf("telegram api error: %s", apiResp.Description)
	}

	return nil
}

func extractUniqueChats(updates []Update) []Chat {
	seen := make(map[int64]struct{})
	chats := make([]Chat, 0)

	add := func(c *Chat) {
		if c == nil || c.ID == 0 {
			return
		}
		if _, exists := seen[c.ID]; !exists {
			seen[c.ID] = struct{}{}
			chats = append(chats, *c)
		}
	}

	for _, u := range updates {
		if u.Message.Chat.ID != 0 {
			add(&u.Message.Chat)
		}
	}
	return chats
}
