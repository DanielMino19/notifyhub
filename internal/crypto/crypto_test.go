package crypto

import (
	"strings"
	"testing"
)

const testKey = "0001020304050607080910111213141516171819202122232425262728293031"

func TestRoundTrip(t *testing.T) {
	tests := []struct{ name, plain string }{
		{"empty", ""},
		{"ascii", "s3cr3t-app-password"},
		{"unicode", "contraseña-ñandú-🔐"},
		{"long", strings.Repeat("x", 10_000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enc, err := Encrypt(testKey, tt.plain)
			if err != nil {
				t.Fatalf("Encrypt: %v", err)
			}
			if tt.plain != "" && strings.Contains(enc, tt.plain) {
				t.Fatal("ciphertext contains plaintext")
			}
			got, err := Decrypt(testKey, enc)
			if err != nil {
				t.Fatalf("Decrypt: %v", err)
			}
			if got != tt.plain {
				t.Fatalf("round trip mismatch")
			}
		})
	}
}

func TestEncryptIsNonDeterministic(t *testing.T) {
	a, _ := Encrypt(testKey, "same")
	b, _ := Encrypt(testKey, "same")
	if a == b {
		t.Fatal("two encryptions of the same plaintext must differ (random nonce)")
	}
}

func TestInvalidKey(t *testing.T) {
	for name, key := range map[string]string{
		"empty": "", "not hex": strings.Repeat("g", 64), "16 bytes": strings.Repeat("ab", 16), "33 bytes": strings.Repeat("ab", 33),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Encrypt(key, "x"); err == nil {
				t.Error("Encrypt accepted invalid key")
			}
			if _, err := Decrypt(key, "eA=="); err == nil {
				t.Error("Decrypt accepted invalid key")
			}
		})
	}
}

func TestDecryptFailures(t *testing.T) {
	enc, _ := Encrypt(testKey, "hello")
	otherKey := strings.Repeat("11", 32)

	tampered := []byte(enc)
	// flip a character inside the ciphertext body
	if tampered[len(tampered)-6] == 'A' {
		tampered[len(tampered)-6] = 'B'
	} else {
		tampered[len(tampered)-6] = 'A'
	}

	tests := []struct{ name, key, data string }{
		{"wrong key", otherKey, enc},
		{"tampered", testKey, string(tampered)},
		{"not base64", testKey, "!!!not-base64!!!"},
		{"too short", testKey, "YWJj"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Decrypt(tt.key, tt.data); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
