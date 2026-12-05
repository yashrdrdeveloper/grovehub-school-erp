package helpers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"

	"grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/constants"
)

// ErrInvalidPasswordHash shares the service error identity with existing callers.
var ErrInvalidPasswordHash = credential.ErrInvalidPasswordHash

func HashPassword(password string) (string, error) {
	salt := make([]byte, constants.HashSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	derivedKey := argon2.IDKey(
		[]byte(password),
		salt,
		constants.HashTime,
		constants.HashMemory,
		constants.HashThreads,
		constants.HashKeyLength,
	)

	return fmt.Sprintf(
		"$%s$v=%d$m=%d,t=%d,p=%d$%s$%s",
		constants.HashAlgorithm,
		constants.HashVersion,
		constants.HashMemory,
		constants.HashTime,
		constants.HashThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(derivedKey),
	), nil
}

func VerifyPassword(password, encodedHash string) (bool, error) {
	parameters, salt, expectedHash, err := parsePasswordHash(encodedHash)
	if err != nil {
		return false, err
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		parameters.time,
		parameters.memory,
		parameters.threads,
		uint32(len(expectedHash)),
	)

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
