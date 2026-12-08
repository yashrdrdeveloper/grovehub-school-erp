package constants

import "time"

const (
	DevelopmentAuthenticationWarning  = "Integration development authentication bypass enabled for loopback clients only; never enable in production"
	EncryptionKeyUnavailableWarning   = "integration encryption key not configured; OAuth providers disabled"
	GmailProviderUnavailableWarning   = "gmail provider not configured; OAuth and tests disabled"
	OutlookProviderUnavailableWarning = "Outlook OAuth not configured; Outlook actions disabled"
	WatchRenewalTimeout               = 4 * time.Minute
	WatchRenewalInterval              = 5 * time.Minute
	WatchRenewalIncompleteMessage     = "Integration watch renewal incomplete"
)
