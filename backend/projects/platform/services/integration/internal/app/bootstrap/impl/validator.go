package impl

import (
	validator "grovehub/services/integration/internal/app/validators/connection"
	validatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

func newValidator() validator.ConnectionValidator { return validatorimpl.NewConnectionValidator() }
