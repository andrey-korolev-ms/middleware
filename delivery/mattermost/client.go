package mattermost

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// message — payload incoming webhook Mattermost.
type message struct {
	Text     string `json:"text"`
	Channel  string `json:"channel,omitempty"`
	Username string `json:"username,omitempty"`
	IconURL  string `json:"icon_url,omitempty"`
}

// Client реализует интерфейс Sender (см. transport/http).
type Client struct {
	webhookURL string
	channel    string
	username   string
	http       *http.Client
}

func NewClient(webhookURL, channel, username string) *Client {
	return &Client{
		webhookURL: webhookURL,
		channel:    channel,
		username:   username,
		http:       &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) Send(ctx context.Context, text string) error {
	msg := message{
		Text:     text,
		Channel:  c.channel,
		Username: c.username,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal mattermost message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("post to mattermost: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("mattermost returned %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}
