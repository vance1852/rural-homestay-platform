package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

// Hash returns the SHA256 hash of the input string.
func Hash(input string) string {
	h := sha256.New()
	h.Write([]byte(input))
	return hex.EncodeToString(h.Sum(nil))
}

// HashBytes returns the SHA256 hash of the input bytes.
func HashBytes(input []byte) string {
	h := sha256.New()
	h.Write(input)
	return hex.EncodeToString(h.Sum(nil))
}
