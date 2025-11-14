package util

import (
	"crypto/rand"
	"math/big"
)

// GenerateRandomID generates a cryptographically secure random positive int64 ID
func GenerateRandomID() (int64, error) {
	// Generate random number between 1 and max int64
	max := big.NewInt(9223372036854775807) // max int64
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return 0, err
	}
	// Ensure it's at least 1
	return n.Int64() + 1, nil
}
