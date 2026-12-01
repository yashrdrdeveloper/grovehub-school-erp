package contracts

import (
	"context"

	"grovehub/services/foundation/internal/app/bootstrap/constants"
)

type SchemaCheck struct {
	Run func(context.Context) error
	Err error
}

type SchemaChecks map[constants.SchemaCheckType]SchemaCheck
