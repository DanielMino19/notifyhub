package config

import (
	"encoding/hex"
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUrl string
	Port  string

	EncryptionKey string

	// SMTP (Gmail)
	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string

	// Twilio
	TwilioSID          string
	TwilioToken        string
	TwilioFromSMS      string
	TwilioFromWhatsApp string
}

func Load() *Config {
	_ = godotenv.Load() // .env is optional; real environments use env vars

	return &Config{
		DBUrl: os.Getenv("DATABASE_URL"),
		Port:  os.Getenv("PORT"),

		EncryptionKey: os.Getenv("ENCRYPTION_KEY"),

		SMTPHost: os.Getenv("SMTP_HOST"),
		SMTPPort: os.Getenv("SMTP_PORT"),
		SMTPUser: os.Getenv("SMTP_USER"),
		SMTPPass: os.Getenv("SMTP_PASS"),

		TwilioSID:          os.Getenv("TWILIO_SID"),
		TwilioToken:        os.Getenv("TWILIO_TOKEN"),
		TwilioFromSMS:      os.Getenv("TWILIO_FROM_SMS"),
		TwilioFromWhatsApp: os.Getenv("TWILIO_FROM_WHATSAPP"),
	}
}

// Validate checks the settings the API cannot start without and applies defaults.
func (c *Config) Validate() error {
	if c.DBUrl == "" {
		return errors.New("DATABASE_URL is required")
	}
	if key, err := hex.DecodeString(c.EncryptionKey); err != nil || len(key) != 32 {
		return errors.New("ENCRYPTION_KEY must be a 64-character hex string (32 bytes)")
	}
	if c.Port == "" {
		c.Port = "3000"
	}
	return nil
}
