package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/account"
)

func NextStatus(status entity.AccountStatus, action string) (entity.AccountStatus, error) {
	switch action {
	case "suspend":
		if utils.IsEqual(status, entity.Active) {
			return entity.Suspended, nil
		}
	case "activate":
		if utils.IsEqual(status, entity.Suspended) {
			return entity.Active, nil
		}
	case "deactivate":
		if utils.IsNotEqual(status, entity.Deactivated) {
			return entity.Deactivated, nil
		}
	}
	return "", account.ErrInvalidStatusTransition
}
