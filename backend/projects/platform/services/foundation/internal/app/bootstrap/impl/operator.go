package impl

import (
	"context"

	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/services/foundation/internal/app/bootstrap/constants"
)

func NewOperatorRegistration(migrate func(context.Context, *gorm.DB) error) platformbootstrap.Service[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: constants.ServiceName,
		MigrationPlan: platformbootstrap.Migration[*gorm.DB]{
			Target: platformbootstrap.BusinessDatabase,
			Run:    migrate,
		},
	}
}
