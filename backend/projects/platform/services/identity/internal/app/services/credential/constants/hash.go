package constants

import "golang.org/x/crypto/argon2"

const (
	HashAlgorithm      = "argon2id"
	PasswordHashFormat = "$%s$v=%d$m=%d,t=%d,p=%d$%s$%s"
	HashVersion        = argon2.Version
	HashMemory         = 64 * 1024
	HashTime           = 3
	HashThreads        = 1
	HashSaltLength     = 16
	HashKeyLength      = 32

	MaxHashMemory    = 256 * 1024
	MaxHashTime      = 10
	MaxHashThreads   = 8
	MaxHashKeyLength = 64
)
