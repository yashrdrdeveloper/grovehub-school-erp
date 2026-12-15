package contracts

import (
	"context"
	coreerrors "grovehub/libs/core/errors"
	"grovehub/services/audit/internal/app/bootstrap/constants"
)

type SchemaCheck struct {
	Run        func(context.Context) error
	Definition coreerrors.Definition
}

type SchemaChecks map[constants.SchemaCheckType]SchemaCheck
