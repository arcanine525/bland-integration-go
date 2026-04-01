package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Bland  BlandConfig
	Twilio TwilioConfig
	Server ServerConfig
}

type BlandConfig struct {
	APIKey           string
	APIURL           string
	EncryptedKey     string
	DefaultPathwayID string
	DefaultVoice     string
	DefaultModel     string
	DefaultLanguage  string
	Timeout          time.Duration
	MaxRetries       int
}

type TwilioConfig struct {
	AccountSID string
	AuthToken  string
	AddressSID string
	BundleSID  string
}

type ServerConfig struct {
	Address    string
	WebhookURL string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	cfg := &Config{
		Bland: BlandConfig{
			APIKey:           getEnv("BLAND_API_KEY", ""),
			APIURL:           getEnv("BLAND_API_URL", "https://api.bland.ai/v1"),
			EncryptedKey:     getEnv("BLAND_ENCRYPTED_KEY", ""),
			DefaultPathwayID: getEnv("BLAND_DEFAULT_PATHWAY_ID", ""),
			DefaultVoice:     getEnv("BLAND_DEFAULT_VOICE", "nat"),
			DefaultModel:     getEnv("BLAND_DEFAULT_MODEL", "enhanced"),
			DefaultLanguage:  getEnv("BLAND_DEFAULT_LANGUAGE", "en-AU"),
			Timeout:          time.Duration(getEnvInt("BLAND_TIMEOUT", 30)) * time.Second,
			MaxRetries:       getEnvInt("BLAND_MAX_RETRIES", 3),
		},
		Twilio: TwilioConfig{
			AccountSID: getEnv("TWILIO_ACCOUNT_SID", ""),
			AuthToken:  getEnv("TWILIO_AUTH_TOKEN", ""),
			AddressSID: getEnv("TWILIO_ADDRESS_SID", ""),
			BundleSID:  getEnv("TWILIO_BUNDLE_SID", ""),
		},
		Server: ServerConfig{
			Address:    getEnv("SERVER_ADDRESS", ":8080"),
			WebhookURL: getEnv("BLAND_WEBHOOK_URL", ""),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Bland.APIKey == "" {
		return fmt.Errorf("BLAND_API_KEY is required")
	}
	if c.Bland.EncryptedKey == "" {
		return fmt.Errorf("BLAND_ENCRYPTED_KEY is required")
	}
	if c.Twilio.AccountSID == "" {
		return fmt.Errorf("TWILIO_ACCOUNT_SID is required")
	}
	if c.Twilio.AuthToken == "" {
		return fmt.Errorf("TWILIO_AUTH_TOKEN is required")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}
