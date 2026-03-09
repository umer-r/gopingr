package genid

import (
	"crypto/rand"
	"encoding/hex"
)

// New returns a short hex ID (24 chars ~ 12 random bytes).
func New() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
