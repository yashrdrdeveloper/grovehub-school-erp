package helpers

import (
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/config"
	"grovehub/services/identity/internal/app/config/constants"
	confighelpers "grovehub/services/identity/internal/app/config/helpers"
)

// ValidateConfig enforces runtime requirements before any worker is started.
func ValidateConfig(settings config.Config) error {
	switch {
	case utils.IsNotEqual(len(settings.EncryptionKey), constants.KeySize):
		return constants.ErrEncryptionKey
	case !confighelpers.TrustedProofURL(settings.SetupURL):
		return constants.ErrSetupURL
	case !confighelpers.TrustedProofURL(settings.ResetURL):
		return constants.ErrResetURL
	}
	return nil
}
