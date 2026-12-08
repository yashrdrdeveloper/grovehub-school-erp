package helpers

import (
	"context"
	"fmt"

	"grovehub/libs/core/utils"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
	"grovehub/services/foundation/internal/app/bootstrap/contracts"
)

// CheckSchema runs read-only checks in parent-before-child order.
func CheckSchema(ctx context.Context, checks contracts.SchemaChecks) error {
	order := []constants.SchemaCheckType{
		constants.PersonSchema,
		constants.ContactSchema,
	}

	for _, key := range order {
		check, exists := checks[key]
		if !exists || utils.IsNull(check.Run) || utils.IsNull(check.Err) {
			return constants.ErrSchemaCheckRequired
		}

		if err := check.Run(ctx); err != nil {
			return fmt.Errorf(constants.SchemaCheckErrorFormat, check.Err, err)
		}
	}

	return nil
}
