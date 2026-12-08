package helpers

import (
	"grovehub/libs/core/utils"
	lifecycle "grovehub/services/identity/internal/app/constants/domain"
	"grovehub/services/identity/internal/app/services/account"
)

func NextStatus(status lifecycle.AccountStatus, action string) (lifecycle.AccountStatus, error) {
	switch action {
	case lifecycle.Suspend:
		if utils.IsEqual(status, lifecycle.Active) {
			return lifecycle.Suspended, nil
		}
	case lifecycle.Activate:
		if utils.IsEqual(status, lifecycle.Suspended) {
			return lifecycle.Active, nil
		}
	case lifecycle.Deactivate:
		if utils.IsNotEqual(status, lifecycle.Deactivated) {
			return lifecycle.Deactivated, nil
		}
	}
	return "", account.ErrInvalidStatusTransition
}
