package domain

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

// NewReferenceID generates an editable identifier separate from database keys.
func NewReferenceID() (string, error) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var id [4]byte
	for i := range id {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", fmt.Errorf("generate reference ID: %w", err)
		}
		id[i] = alphabet[n.Int64()]
	}
	return string(id[:]), nil
}

// ReferenceID normalizes editable identifiers and limits their alphabet and size.
func ReferenceID(value string) (string, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if len(value) < 1 || len(value) > 4 {
		return "", Invalid("ID must contain 1 to 4 letters (A-Z) or digits (0-9)")
	}
	for _, r := range value {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return "", Invalid("ID must contain 1 to 4 letters (A-Z) or digits (0-9)")
		}
	}
	return value, nil
}
