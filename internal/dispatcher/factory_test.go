package dispatcher

import (
	"testing"

	"github.com/DanielMino19/notifyhub/internal/config"
)

func TestNew(t *testing.T) {
	cfg := &config.Config{}
	for _, typ := range []string{"email", "sms", "whatsapp"} {
		d, err := New(typ, cfg)
		if err != nil || d == nil {
			t.Errorf("New(%q) = %v, %v; want dispatcher", typ, d, err)
		}
	}
	for _, typ := range []string{"", "telegram", "EMAIL"} {
		if d, err := New(typ, cfg); err == nil || d != nil {
			t.Errorf("New(%q) should fail, got %v", typ, d)
		}
	}
}
