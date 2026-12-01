package helpers

import (
	"errors"
	"net/url"

	"grovehub/services/identity/internal/app/bootstrap/constants"
	"grovehub/services/identity/internal/app/config"
)

// ValidateConfig preserves runtime startup requirements independently of wiring.
func ValidateConfig(settings config.Config, approvalEnabled bool) error {
	if len(settings.EncryptionKey) != 32 {
		return errors.New(constants.EncryptionKeyRequired)
	}

	if approvalEnabled {
		link, err := url.Parse(settings.SetupURL)
		if err != nil || link.Scheme != "https" || link.Hostname() == "" || link.User != nil || link.Fragment != "" {
			return errors.New(constants.TrustedSetupRequired)
		}
	}

	return nil
}
