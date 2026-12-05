package entity

import "grovehub/libs/platform/scope"

type Capability struct {
	Code                 string
	Scope                scope.Level
	RegisteredByWorkload string
}
