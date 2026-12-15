package impl

import (
	providercontracts "grovehub/services/integration/internal/app/adapters/contracts"
	mail "grovehub/services/integration/internal/app/adapters/mail"
	mailcontracts "grovehub/services/integration/internal/app/adapters/mail/contracts"
	"grovehub/services/integration/internal/app/adapters/mail/gmail"
	mailfactory "grovehub/services/integration/internal/app/adapters/mail/operations/build"
	"grovehub/services/integration/internal/app/adapters/mail/outlook"
	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
	config "grovehub/services/integration/internal/app/config"
	webhookrestricted "grovehub/services/integration/internal/app/controller/webhook/restricted"
)

type adapterDependencies struct {
	registry        providercontracts.Registry
	actions         providercontracts.ActionRegistry
	oauth           mailcontracts.OAuthRegistry
	watcher         mail.Watcher
	oauthConfigured bool
	gmailAvailable  bool
	key             []byte
	push            config.GmailPush
}

func (b *composition) newAdapters(settings config.Providers) (adapterDependencies, error) {
	var gmailClient *gmail.Client
	var outlookClient *outlook.Client
	if len(settings.CredentialKey) == 0 {
		b.logger.Warn(bootstrapconstants.EncryptionKeyUnavailableWarning)
	}
	if settings.GmailAvailable {
		gmailClient = gmail.NewClient(settings.Gmail)
	} else {
		b.logger.Warn(bootstrapconstants.GmailProviderUnavailableWarning)
	}
	if settings.OutlookAvailable {
		outlookClient = outlook.NewClient(settings.Outlook)
	} else {
		b.logger.Warn(bootstrapconstants.OutlookProviderUnavailableWarning)
	}
	runtime, err := mailfactory.NewFactory().Build(gmail.NewStrategy(gmailClient), outlook.NewStrategy(outlookClient))
	if err != nil {
		return adapterDependencies{}, err
	}
	var watcher mail.Watcher
	if gmailClient != nil {
		watcher = gmailClient
	}
	return adapterDependencies{
		registry:        runtime.Registry,
		actions:         runtime.Actions,
		oauth:           runtime.OAuth,
		watcher:         watcher,
		oauthConfigured: gmailClient != nil || outlookClient != nil,
		gmailAvailable:  gmailClient != nil,
		key:             settings.CredentialKey,
		push:            settings.Push,
	}, nil
}

func newWebhookVerifier(push config.GmailPush) (webhookrestricted.PushVerifier, mail.PushDecoder) {
	return gmail.NewPushVerifier(push.Audience, push.ServiceAccount), gmail.DecodePush
}
