package secret

import "time"

// Secret est le payload chiffré stocké dans Drive.
type Secret struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Project   string            `json:"project"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	Payload   map[string][]byte `json:"payload"`
	Meta      map[string]string `json:"meta"`
}

// Type définit le contrat pour un type de secret.
type Type interface {
	Collect() (Secret, error)
	Restore(s Secret) error
	Validate() error
	Name() string
}
