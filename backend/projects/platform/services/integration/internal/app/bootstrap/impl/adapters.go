package impl

import (
	providercontracts "grovehub/services/integration/internal/app/adapters/contracts"
	mailcontracts "grovehub/services/integration/internal/app/adapters/mail/contracts"
	"grovehub/services/integration/internal/app/adapters/mail/gmail"
	mailfactory "grovehub/services/integration/internal/app/adapters/mail/operations/build"
	"grovehub/services/integration/internal/app/adapters/mail/outlook"
	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
	config "grovehub/services/integration/internal/app/config"
	configimpl "grovehub/services/integration/internal/app/config/impl"
)

type adapterDependencies struct {
	registry providercontracts.Registry
	actions  providercontracts.ActionRegistry
	oauth    mailcontracts.OAuthRegistry
	gmail    *gmail.Client
	outlook  *outlook.Client
	key      []byte
	push     config.GmailPush
}

func (b *builder) newAdapters() (adapterDependencies, error) {
	loader := configimpl.NewEnvironmentLoader()
	gmailConfig, gmailErr := loader.Gmail()
	key, keyErr := loader.CredentialKey()
	var gmailClient *gmail.Client
	if keyErr != nil {
		b.logger.Warn(bootstrapconstants.EncryptionKeyUnavailableWarning)
	}
	if gmailErr == nil && keyErr == nil {
		gmailClient = gmail.NewClient(gmailConfig)
	} else {
		b.logger.Warn(bootstrapconstants.GmailProviderUnavailableWarning)
	}

	outlookConfig, outlookErr := loader.Outlook()
	var outlookClient *outlook.Client
	if outlookErr == nil && keyErr == nil {
		outlookClient = outlook.NewClient(outlookConfig)
	} else {
		b.logger.Warn(bootstrapconstants.OutlookProviderUnavailableWarning)
	}

	runtime, err := mailfactory.NewFactory().Build(gmail.NewStrategy(gmailClient), outlook.NewStrategy(outlookClient))
	if err != nil {
		return adapterDependencies{}, err
	}
	return adapterDependencies{
		registry: runtime.Registry,
		actions:  runtime.Actions,
		oauth:    runtime.OAuth,
		gmail:    gmailClient,
		outlook:  outlookClient,
		key:      key,
		push:     loader.GmailPush(),
	}, nil
}
