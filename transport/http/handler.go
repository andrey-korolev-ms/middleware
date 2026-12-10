package http

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"middleware/domain"
)

// Sender — то, что нужно транспорту от слоя доставки.
type Sender interface {
	Send(ctx context.Context, text string) error
}

// GitLabWebhookHandler принимает вебхуки GitLab и передаёт их дальше.
type GitLabWebhookHandler struct {
	secret    string
	sender    Sender
	transform func(payload map[string]any, eventType string) string
	logger    *log.Logger
}

func NewGitLabWebhookHandler(secret string, sender Sender) *GitLabWebhookHandler {
	return &GitLabWebhookHandler{
		secret:    secret,
		sender:    sender,
		transform: domain.TransformGitLabEvent,
		logger:    log.Default(),
	}
}

func (h *GitLabWebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if r.Method != http.MethodPost {
		http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	if h.secret != "" && r.Header.Get("X-Gitlab-Token") != h.secret {
		h.logger.Printf("Несовпадение X-Gitlab-Token")
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}

	// Отвечаем 200 сразу — GitLab не любит ждать.
	w.WriteHeader(http.StatusOK)

	eventType := r.Header.Get("X-Gitlab-Event")
	h.logger.Printf("Получен вебхук: %s (%d байт)", eventType, len(body))

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		h.logger.Printf("Не удалось разобрать JSON: %v", err)
		return
	}

	text := h.transform(payload, eventType)
	h.logger.Printf("Сформировано сообщение:\n%s", text)

	if err := h.sender.Send(r.Context(), text); err != nil {
		h.logger.Printf("Ошибка отправки в Mattermost: %v", err)
		return
	}

	h.logger.Printf("Отправлено в Mattermost за %s", time.Since(start))
}
