package impl

import config "grovehub/services/integration/internal/app/config"

// LoadProviders preserves optional provider availability when configuration is absent.
func LoadProviders() config.Providers {
	loader := NewEnvironmentLoader()
	gmail, gmailErr := loader.Gmail()
	outlook, outlookErr := loader.Outlook()
	key, keyErr := loader.CredentialKey()
	return config.Providers{Gmail: gmail, GmailAvailable: gmailErr == nil && keyErr == nil, Outlook: outlook, OutlookAvailable: outlookErr == nil && keyErr == nil, CredentialKey: key, Push: loader.GmailPush()}
}
