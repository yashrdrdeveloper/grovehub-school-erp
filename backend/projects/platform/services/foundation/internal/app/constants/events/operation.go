package events

// Operation describes the Foundation aggregate lifecycle change in an event.
// Keep this domain-owned rather than adding it to generic libs/core.
type Operation string

const (
	Created     Operation = "CREATED"
	Updated     Operation = "UPDATED"
	Deactivated Operation = "DEACTIVATED"
)

// ValidOperation reports whether the lifecycle operation belongs to Foundation.
func ValidOperation(operation Operation) bool {
	switch operation {
	case Created, Updated, Deactivated:
		return true
	default:
		return false
	}
}
