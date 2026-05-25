package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

const (
	magic     = "RVT\x01"
	magicLen  = 4
	nonceLen  = 12
	tagLen    = 16
)

// Encrypt chiffre les données avec AES-256-GCM en utilisant la passphrase.
// Le format du blob est : magic (4) || salt (32) || nonce (12) || ciphertext || tag (16)
func Encrypt(plaintext []byte, passphrase string) ([]byte, error) {
	key, salt, err := DeriveKey(passphrase, nil)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, nonceLen)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)
	// ciphertext inclut déjà le tag GCM à la fin

	blob := make([]byte, 0, magicLen+saltLen+nonceLen+len(ciphertext))
	blob = append(blob, []byte(magic)...)
	blob = append(blob, salt...)
	blob = append(blob, nonce...)
	blob = append(blob, ciphertext...)

	return blob, nil
}

// Decrypt déchiffre un blob au format radahts-vault.
func Decrypt(blob []byte, passphrase string) ([]byte, error) {
	if len(blob) < magicLen+saltLen+nonceLen+tagLen {
		return nil, fmt.Errorf("blob too short")
	}

	if string(blob[:magicLen]) != magic {
		return nil, fmt.Errorf("invalid magic bytes")
	}

	salt := blob[magicLen : magicLen+saltLen]
	nonce := blob[magicLen+saltLen : magicLen+saltLen+nonceLen]
	ciphertext := blob[magicLen+saltLen+nonceLen:]

	key, _, err := DeriveKey(passphrase, salt)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decryption failed (wrong passphrase or corrupted data): %w", err)
	}

	return plaintext, nil
}
