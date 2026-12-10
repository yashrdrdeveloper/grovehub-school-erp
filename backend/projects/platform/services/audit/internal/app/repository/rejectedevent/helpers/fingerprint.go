package helpers

import (
	"crypto/sha256"
	"encoding/hex"
)

// Fingerprint identifies a rejection without storing its raw event payload.
func Fingerprint(eventType string, payload []byte, reason string) string {
	hash := sha256.New()
	hash.Write([]byte(eventType))
	hash.Write([]byte{0})
	hash.Write([]byte(reason))
	hash.Write([]byte{0})
	hash.Write(payload)
	return hex.EncodeToString(hash.Sum(nil))
}
