// Package persona defines project-owned classification metadata, not authorization grants.
package persona

import "regexp"

type Code string

const MaxPerRole = 64

var pattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

type Definition struct {
	Code Code   `json:"code"`
	Name string `json:"name"`
}

// Known validates the portable code format. The consuming project owns the vocabulary.
func Known(code Code) bool {
	return pattern.MatchString(string(code))
}
