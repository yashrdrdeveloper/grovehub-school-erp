package domain

const (
	ProjectCodePattern           = "^[a-z][a-z0-9_-]{1,63}$"
	WorkloadIdentifierPattern    = `^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$`
	WorkloadKeyIdentifierPattern = `^[a-zA-Z0-9][a-zA-Z0-9_:-]{0,127}$`
	MaxNameBytes                 = 128
	MaxReferenceBytes            = 128
)
