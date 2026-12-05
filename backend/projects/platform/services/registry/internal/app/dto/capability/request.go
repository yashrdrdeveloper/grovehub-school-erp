package capability

import "grovehub/libs/platform/scope"

type Definition struct {
	Code  string      `json:"code"`
	Scope scope.Level `json:"scope"`
}

type RegisterInput struct {
	Capabilities []Definition `json:"capabilities"`
}
