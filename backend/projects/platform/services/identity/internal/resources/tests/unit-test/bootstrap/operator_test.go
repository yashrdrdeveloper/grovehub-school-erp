package bootstrap_test

import (
	"testing"

	"gorm.io/gorm"

	foundationperson "grovehub/services/foundation/client/person"
	bootstrapimpl "grovehub/services/identity/internal/app/bootstrap/impl"
)

func TestOperatorRegistrationSupportsOptionalPersonClient(t *testing.T) {
	serviceWithoutClient := bootstrapimpl.NewOperatorRegistration(nil)
	if len(serviceWithoutClient.Commands(nil)) != 3 {
		t.Fatal("operator commands were not registered without a Foundation client")
	}
	if serviceWithoutClient.Migration().Run != nil {
		t.Fatal("nil migration was changed")
	}

	serviceWithClient := bootstrapimpl.NewOperatorRegistration(nil, func(*gorm.DB) (foundationperson.Client, error) {
		return nil, nil
	})
	if len(serviceWithClient.Commands(nil)) != 3 {
		t.Fatal("operator commands were not registered with a Foundation client")
	}
}
