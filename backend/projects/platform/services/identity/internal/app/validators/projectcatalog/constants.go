package projectcatalogvalidation

const (
	codeExpression       = `^[A-Z][A-Z0-9_]{0,63}$`
	reservedModule       = "IDENTITY"
	reservedCodePrefix   = "IDENTITY_"
	projectCodePrefix    = "PROJECT_"
	maxDisplayNameLength = 128
)
