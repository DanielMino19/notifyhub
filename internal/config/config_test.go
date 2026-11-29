package config

import (
	"strings"
	"testing"
)

const validKey = "0001020304050607080910111213141516171819202122232425262728293031"

func TestValidate(t *testing.T) {
	tests := []struct {
		name     string
		cfg      Config
		wantErr  string
		wantPort string
	}{
		{"ok with port", Config{DBUrl: "postgres://x", EncryptionKey: validKey, Port: "8080"}, "", "8080"},
		{"default port", Config{DBUrl: "postgres://x", EncryptionKey: validKey}, "", "3000"},
		{"missing db", Config{EncryptionKey: validKey}, "DATABASE_URL", ""},
		{"missing key", Config{DBUrl: "postgres://x"}, "ENCRYPTION_KEY", ""},
		{"key not hex", Config{DBUrl: "postgres://x", EncryptionKey: strings.Repeat("z", 64)}, "ENCRYPTION_KEY", ""},
		{"key too short", Config{DBUrl: "postgres://x", EncryptionKey: "abcd"}, "ENCRYPTION_KEY", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if tt.cfg.Port != tt.wantPort {
					t.Fatalf("port = %q, want %q", tt.cfg.Port, tt.wantPort)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}
