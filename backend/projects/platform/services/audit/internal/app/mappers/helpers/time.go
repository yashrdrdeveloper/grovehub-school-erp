package helpers

import "time"

// NormalizeOccurredAt matches the Audit database timestamp precision.
func NormalizeOccurredAt(value time.Time) time.Time {
	return value.UTC().Truncate(time.Microsecond)
}
