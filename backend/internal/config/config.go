package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment string
	HTTPAddr string
	DatabaseURL string
	MetaAppSecret string
	MetaWebhookVerifyToken string
	MaxWebhookBodyBytes int64
	ReadTimeout time.Duration
	WriteTimeout time.Duration
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	c := Config{
		Environment: get("APP_ENV", "development"),
		HTTPAddr: ":" + get("API_PORT", "8080"),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		MetaAppSecret: strings.TrimSpace(os.Getenv("META_APP_SECRET")),
		MetaWebhookVerifyToken: strings.TrimSpace(os.Getenv("META_WEBHOOK_VERIFY_TOKEN")),
		MaxWebhookBodyBytes: 1 << 20,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second,
		ShutdownTimeout: 15 * time.Second,
	}
	if raw := os.Getenv("MAX_WEBHOOK_BODY_BYTES"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64); if err != nil || n < 1024 || n > 10<<20 { return Config{}, fmt.Errorf("MAX_WEBHOOK_BODY_BYTES must be between 1024 and 10485760") }; c.MaxWebhookBodyBytes = n
	}
	if c.Environment == "production" && (c.DatabaseURL == "" || c.MetaAppSecret == "" || c.MetaWebhookVerifyToken == "") { return Config{}, fmt.Errorf("DATABASE_URL, META_APP_SECRET and META_WEBHOOK_VERIFY_TOKEN are required in production") }
	return c, nil
}
func get(k, fallback string) string { if v := strings.TrimSpace(os.Getenv(k)); v != "" { return v }; return fallback }
