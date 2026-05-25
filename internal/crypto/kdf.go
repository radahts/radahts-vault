package crypto

import (
	"crypto/rand"
	"fmt"

	"golang.org/x/crypto/argon2"
)

const (
	saltLen  = 32
	keyLen   = 32
	time     = 3
	memory   = 64 * 1024
	threads  = 4
)

// DeriveKey génère une clé AES-256 à partir d'une passphrase et d'un sel.
// Si salt est nil, un nouveau sel aléatoire est généré.
func DeriveKey(passphrase string, salt []byte) (key []byte, generatedSalt []byte, err error) {
	if salt == nil {
		generatedSalt = make([]byte, saltLen)
		if _, err := rand.Read(generatedSalt); err != nil {
			return nil, nil, fmt.Errorf("failed to generate salt: %w", err)
		}
	} else {
		if len(salt) != saltLen {
			return nil, nil, fmt.Errorf("invalid salt length: expected %d, got %d", saltLen, len(salt))
		}
		generatedSalt = salt
	}

	key = argon2.IDKey([]byte(passphrase), generatedSalt, time, memory, threads, keyLen)
	return key, generatedSalt, nil
}
