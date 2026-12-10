package config

import "os"

type Config struct {
	Port                 string
	GitLabSecretToken    string
	MattermostWebhookURL string
	MattermostChannel    string
	MattermostUsername   string
}

func Load() Config {
	return Config{
		Port:                 envOr("PORT", "8080"),
		GitLabSecretToken:    os.Getenv("GITLAB_SECRET_TOKEN"),
		MattermostWebhookURL: os.Getenv("MATTERMOST_WEBHOOK_URL"),
		MattermostChannel:    os.Getenv("MATTERMOST_CHANNEL"),
		MattermostUsername:   envOr("MATTERMOST_USERNAME", "GitLab Bot"),
	}
}
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
