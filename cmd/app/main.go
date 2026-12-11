package main

import (
	"io"
	"log"
	"net/http"

	mattermost "middleware/delivery/mattermost"
	"middleware/internal/config"
	httptransport "middleware/transport/http"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Ошибка .env")
	}

	cfg := config.Load()

	if cfg.MattermostWebhookURL == "" {
		log.Fatal("MATTERMOST_WEBHOOK_URL не задан")
	}

	sender := mattermost.NewClient(cfg.MattermostWebhookURL, cfg.MattermostChannel, cfg.MattermostUsername)
	webhook := httptransport.NewGitLabWebhookHandler(cfg.GitLabSecretToken, sender)

	mux := http.NewServeMux()
	mux.Handle("/webhook", webhook)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "ok")
	})

	addr := ":" + cfg.Port
	log.Printf("PoC запущен на %s", addr)
	log.Printf("  GitLab → POST %s/webhook", addr)
	log.Printf("  Mattermost → %s", cfg.MattermostWebhookURL)
	if cfg.MattermostChannel != "" {
		log.Printf("  Канал: %s", cfg.MattermostChannel)
	}
	log.Fatal(http.ListenAndServe(addr, mux))
}
