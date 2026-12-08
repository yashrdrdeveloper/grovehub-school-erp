package domain

type PersonStatus string

const (
	PersonStatusActive      PersonStatus = "ACTIVE"
	PersonStatusDeactivated PersonStatus = "DEACTIVATED"
)

// InitialVersion is the version assigned to a newly created Person.
const InitialVersion int64 = 1
