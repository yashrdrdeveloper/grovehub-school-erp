package helpers

import (
	"grovehub/libs/core/utils"
	lifecycle "grovehub/services/identity/internal/app/constants/domain"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/services/account"
)

func NextStatus(status entity.AccountStatus, action string) (entity.AccountStatus, error) {
	switch action {
	case lifecycle.Suspend:
		if utils.IsEqual(status, entity.Active) {
			return entity.Suspended, nil
		}
	case lifecycle.Activate:
		if utils.IsEqual(status, entity.Suspended) {
			return entity.Active, nil
		}
	case lifecycle.Deactivate:
		if utils.IsNotEqual(status, entity.Deactivated) {
			return entity.Deactivated, nil
		}
	}
	return "", account.ErrInvalidStatusTransition
}
