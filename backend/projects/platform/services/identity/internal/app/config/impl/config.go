package impl

import (
	"os"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/config"
	"grovehub/services/identity/internal/app/config/constants"
	"grovehub/services/identity/internal/app/config/helpers"
)

// Load parses environment configuration without starting services or contacting
// dependencies. Runtime validation is separate from operator configuration.
func Load() (config.Config, error) {
	mode := os.Getenv(constants.RBACMode)
	if utils.IsNotEmpty(mode) && utils.IsNotEqual(mode, constants.StrictRBAC) {
		return config.Config{}, constants.ErrStrictRBAC
	}

	settings := config.Config{
		AdminIDs:      helpers.AdminIDs(os.Getenv(constants.AdminAccountIDs)),
		EncryptionKey: helpers.EncryptionKey(os.Getenv(constants.InvitationKey)),
		SetupURL:      os.Getenv(constants.SetupURL),
		ResetURL:      os.Getenv(constants.ResetURL),
		AllowedOrigin: os.Getenv(constants.AllowedOrigin),
	}

	if utils.IsNotEmpty(settings.AllowedOrigin) && !helpers.TrustedOrigin(settings.AllowedOrigin) {
		return config.Config{}, constants.ErrOrigin
	}
	return settings, nil
}

// LoadValidated loads the configuration required by the Identity runtime.
func LoadValidated() (config.Config, error) {
	settings, err := Load()
	if err != nil {
		return config.Config{}, err
	}
	if err := Validate(settings); err != nil {
		return config.Config{}, err
	}
	return settings, nil
}
