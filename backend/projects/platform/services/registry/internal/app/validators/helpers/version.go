package helpers

import "math"

// ValidExpectedVersion mirrors the Registry persistence contract: versions
// start at one and MaxInt64 cannot be incremented safely.
func ValidExpectedVersion(value int64) bool {
	return value >= 1 && value != math.MaxInt64
}
