package bootstrap

import (
	"gorm.io/gorm"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

// Dependencies specifies the typed inputs needed to construct the Registry runtime.
type Dependencies struct {
	DB       *gorm.DB
	Audience string
}

type Service = platformbootstrap.RuntimeService[*gorm.DB, Dependencies, Runtime]
