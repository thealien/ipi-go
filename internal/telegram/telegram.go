// Package telegram is a simple tg message sender, just using http request
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Message struct {
	ChatID int64  `json:"chat_id"`
	Text   string `json:"text"`
}

type Sender struct {
	url  string
	http *http.Client
}

func NewSender(token string) (*Sender, error) {
	if len(token) < 1 {
		return nil, fmt.Errorf("telegram token is empty")
	}

	return &Sender{
		url:  "https://api.telegram.org/bot" + token + "/sendMessage",
		http: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (s *Sender) SendMessage(ctx context.Context, chatID int64, text string) error {
	message := map[string]any{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "HTML",
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.http.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("telegram: status %d: %s", resp.StatusCode, b)
	}
	return nil
}
