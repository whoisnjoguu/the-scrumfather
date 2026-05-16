package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port             int
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	DBSchema         string
	RedisAddr        string
	RedisPassword    string
	SlackBotToken    string
	SlackSignSecret  string
	JiraBaseURL      string
	JiraEmail        string
	JiraAPIToken     string
	JiraProjectKey   string
	NotificationMode string // "silent", "thread", "dm"
}

func Load() *Config {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	if port == 0 {
		port = 8080
	}

	mode := os.Getenv("NOTIFICATION_MODE")
	if mode == "" {
		mode = "thread"
	}

	return &Config{
		Port:             port,
		DBHost:           os.Getenv("POSTGRES_DB_HOST"),
		DBPort:           os.Getenv("POSTGRES_DB_PORT"),
		DBUser:           os.Getenv("POSTGRES_DB_USERNAME"),
		DBPassword:       os.Getenv("POSTGRES_DB_PASSWORD"),
		DBName:           os.Getenv("POSTGRES_DB_DATABASE"),
		DBSchema:         os.Getenv("POSTGRES_DB_SCHEMA"),
		RedisAddr:        envOrDefault("REDIS_HOST", "localhost:6379"),
		RedisPassword:    os.Getenv("REDIS_PASSWORD"),
		SlackBotToken:    os.Getenv("SLACK_BOT_TOKEN"),
		SlackSignSecret:  os.Getenv("SLACK_SIGNING_SECRET"),
		JiraBaseURL:      os.Getenv("JIRA_BASE_URL"),
		JiraEmail:        os.Getenv("JIRA_EMAIL"),
		JiraAPIToken:     os.Getenv("JIRA_API_TOKEN"),
		JiraProjectKey:   envOrDefault("JIRA_PROJECT_KEY", "ENG"),
		NotificationMode: mode,
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
