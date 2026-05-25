package crypto

import (
	"bytes"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	plaintext := []byte(`{"type":"android","project":"com.example.app"}`)
	passphrase := "super-secret-passphrase-123"

	blob, err := Encrypt(plaintext, passphrase)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	if len(blob) < magicLen+saltLen+nonceLen+tagLen {
		t.Fatalf("blob too short: %d", len(blob))
	}

	if string(blob[:magicLen]) != magic {
		t.Fatalf("invalid magic: %q", blob[:magicLen])
	}

	decrypted, err := Decrypt(blob, passphrase)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestDecryptWrongPassphrase(t *testing.T) {
	plaintext := []byte("secret data")
	blob, err := Encrypt(plaintext, "correct-passphrase")
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	_, err = Decrypt(blob, "wrong-passphrase")
	if err == nil {
		t.Fatal("expected error for wrong passphrase")
	}
}
