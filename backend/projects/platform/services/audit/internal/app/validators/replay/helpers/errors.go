package helpers

import "grovehub/services/audit/internal/app/validators/replay/constants"

func InvalidDTO(error) error {
	return constants.ErrInvalid
}
