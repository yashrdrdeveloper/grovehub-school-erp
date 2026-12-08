package authorization

type PersonaCode string

const MaxPersonasPerRole = 64
const PersonaCodePattern = `^[A-Z][A-Z0-9_]{0,63}$`

type PersonaDefinition struct {
	Code PersonaCode `json:"code"`
	Name string      `json:"name"`
}
