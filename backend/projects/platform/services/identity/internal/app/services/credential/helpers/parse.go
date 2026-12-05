package helpers

import (
	"encoding/base64"
	"strconv"
	"strings"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/credential/constants"
)

type passwordHashParameters struct {
	memory  uint32
	time    uint32
	threads uint8
}

func parsePasswordHash(encodedHash string) (passwordHashParameters, []byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")
	if utils.IsNotEqual(len(parts), 6) || utils.IsNotEmpty(parts[0]) || utils.IsNotEqual(parts[1], constants.HashAlgorithm) {
		return passwordHashParameters{}, nil, nil, ErrInvalidPasswordHash
	}

	version, err := parseHashUint(parts[2], "v=", 8)
	if err != nil || utils.IsNotEqual(int(version), constants.HashVersion) {
		return passwordHashParameters{}, nil, nil, ErrInvalidPasswordHash
	}

	parameters, err := parseHashParameters(parts[3])
	if err != nil {
		return passwordHashParameters{}, nil, nil, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < constants.HashSaltLength {
		return passwordHashParameters{}, nil, nil, ErrInvalidPasswordHash
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) < 1 || len(expectedHash) > constants.MaxHashKeyLength {
		return passwordHashParameters{}, nil, nil, ErrInvalidPasswordHash
	}

	return parameters, salt, expectedHash, nil
}

func parseHashParameters(value string) (passwordHashParameters, error) {
	parts := strings.Split(value, ",")
	if utils.IsNotEqual(len(parts), 3) {
		return passwordHashParameters{}, ErrInvalidPasswordHash
	}

	memory, err := parseHashUint(parts[0], "m=", 32)
	if err != nil || memory < 1 || memory > constants.MaxHashMemory {
		return passwordHashParameters{}, ErrInvalidPasswordHash
	}
	timeCost, err := parseHashUint(parts[1], "t=", 32)
	if err != nil || timeCost < 1 || timeCost > constants.MaxHashTime {
		return passwordHashParameters{}, ErrInvalidPasswordHash
	}
	threads, err := parseHashUint(parts[2], "p=", 8)
	if err != nil || threads < 1 || threads > constants.MaxHashThreads {
		return passwordHashParameters{}, ErrInvalidPasswordHash
	}

	return passwordHashParameters{
		memory:  uint32(memory),
		time:    uint32(timeCost),
		threads: uint8(threads),
	}, nil
}

func parseHashUint(value, prefix string, bitSize int) (uint64, error) {
	if !strings.HasPrefix(value, prefix) {
		return 0, ErrInvalidPasswordHash
	}
	number, err := strconv.ParseUint(strings.TrimPrefix(value, prefix), 10, bitSize)
	if err != nil {
		return 0, ErrInvalidPasswordHash
	}
	return number, nil
}
