package channel

import (
	"context"
	"errors"
	"testing"
)

func TestValidType(t *testing.T) {
	tests := map[string]bool{
		"email": true, "sms": true, "whatsapp": true,
		"": false, "EMAIL": false, "telegram": false, "sms ": false,
	}
	for in, want := range tests {
		if got := ValidType(in); got != want {
			t.Errorf("ValidType(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestCreateChannelRejectsInvalidType(t *testing.T) {
	// The repository is never reached when validation fails, so nil is safe.
	svc := NewService(nil, "")
	_, err := svc.CreateChannel(context.Background(), "tenant", "telegram")
	if !errors.Is(err, ErrInvalidType) {
		t.Fatalf("err = %v, want ErrInvalidType", err)
	}
}

func TestAddCredentialRejectsEmpty(t *testing.T) {
	svc := NewService(nil, "")
	for _, tt := range []struct{ key, val string }{{"", "v"}, {"k", ""}, {"", ""}} {
		_, err := svc.AddCredential(context.Background(), "t", "c", tt.key, tt.val)
		if !errors.Is(err, ErrInvalidCredential) {
			t.Errorf("AddCredential(%q,%q) err = %v, want ErrInvalidCredential", tt.key, tt.val, err)
		}
	}
}
