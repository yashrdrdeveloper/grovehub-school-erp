package contracts

import (
	coreerrors "grovehub/libs/core/errors"
	"grovehub/services/audit/internal/app/bootstrap/constants"
)

type SchemaCheck struct {
	Run        func() error
	Definition coreerrors.Definition
}

type SchemaChecks map[constants.SchemaCheckType]SchemaCheck
