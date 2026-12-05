package helpers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
)

func NewSecret(size int) (string, error) {
	if size <= 0 || size > authconstants.MaxSecretBytes {
		return "", auth.ErrInvalidSecretSize
	}
	raw := make([]byte, size)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func Digest(secret string, expectedBytes int) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(secret)
	if err != nil || utils.IsNotEqual(len(raw), expectedBytes) {
		return "", auth.ErrInvalidCredentialEncoding
	}
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:]), nil
}
