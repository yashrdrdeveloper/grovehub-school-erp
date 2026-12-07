package constants

const (
	SourcePattern        = `^[a-z][a-z0-9_-]{0,79}$`
	ActivityTokenPattern = `^[A-Z][A-Z0-9_]{0,127}$`
	EventTypePattern     = `^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_]*)+\.v[1-9][0-9]*$`
)
