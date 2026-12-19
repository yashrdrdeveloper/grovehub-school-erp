// Package utils exposes domain-agnostic conversions and normalization.
package utils

import (
	"grovehub/libs/core/utils/internal/src/contracts"
	"grovehub/libs/core/utils/internal/src/operations/normalize"
	"grovehub/libs/core/utils/internal/src/operations/strings"
	"grovehub/libs/core/utils/internal/src/operations/validation"
)

// OptionalString converts an empty string to nil for nullable fields.
func OptionalString(value string) *string {
	return strings.OptionalString(value)
}

// NullableString dereferences a nullable string, defaulting nil to "".
func NullableString(value *string) string {
	return strings.NullableString(value)
}

func GetEnvString(name string) string {
	return strings.GetEnvString(name)
}

func GetEnvStringOrDefault(name, fallback string) string {
	return strings.GetEnvStringOrDefault(name, fallback)
}

var (
	ErrInvalidEmail  = contracts.ErrInvalidEmail
	ErrInvalidPhone  = contracts.ErrInvalidPhone
	ErrInvalidUUIDv7 = contracts.ErrInvalidUUIDv7
	ErrInvalidUUID   = contracts.ErrInvalidUUID
	ErrInvalidText   = contracts.ErrInvalidText
	ErrInvalidTime   = contracts.ErrInvalidTime
)

func NormalizeEmail(value string) (string, error) {
	return normalize.NormalizeEmail(value)
}

func NormalizePhone(value string) (string, error) {
	return normalize.NormalizePhone(value)
}

func NormalizePhoneCharacters(value string) (string, error) {
	return normalize.NormalizePhoneCharacters(value)
}

func NormalizeUUIDv7(value string) (string, error) {
	return normalize.NormalizeUUIDv7(value)
}

func NormalizeRFC3339UTC(value string) (string, error) {
	return normalize.NormalizeRFC3339UTC(value)
}

func ValidateUUID(value string) error {
	return normalize.ValidateUUID(value)
}

// IsValidUUID reports whether value is a canonical, nonzero UUID.
func IsValidUUID(value string) bool {
	return ValidateUUID(value) == nil
}

// IsInvalidUUID is the inverse of IsValidUUID.
func IsInvalidUUID(value string) bool {
	return !IsValidUUID(value)
}

func NormalizeText(value string, maxBytes int) (string, error) {
	return normalize.NormalizeText(value, maxBytes)
}

func NormalizeStrictRFC3339UTC(value string) (string, error) {
	return normalize.NormalizeStrictRFC3339UTC(value)
}

func IsEmpty(value any) bool {
	return validation.IsEmpty(value)
}

func IsNotEmpty(value any) bool {
	return !IsEmpty(value)
}

func IsNull(value any) bool {
	return validation.IsNull(value)
}

func IsNotNull(value any) bool {
	return !IsNull(value)
}

// IsEqual compares values of the same comparable type.
func IsEqual[T comparable](left, right T) bool {
	return validation.IsEqual(left, right)
}

// IsNotEqual reports whether comparable values differ.
func IsNotEqual[T comparable](left, right T) bool {
	return validation.IsNotEqual(left, right)
}
