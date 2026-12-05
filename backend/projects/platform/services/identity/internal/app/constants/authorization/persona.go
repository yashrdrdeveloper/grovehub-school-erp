package authorization

type PersonaCode string

const MaxPersonasPerRole = 64

type PersonaDefinition struct {
	Code PersonaCode `json:"code"`
	Name string      `json:"name"`
}
