package impl

import (
	"encoding/base64"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"net/url"
	"os"
	"strings"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/services/integration/internal/app/config"
	configconstants "grovehub/services/integration/internal/app/config/constants"
	integrationconstants "grovehub/services/integration/internal/app/constants"
	providerconstants "grovehub/services/integration/internal/app/constants/provider"
)

type environmentLoader struct{}

func NewEnvironmentLoader() config.Loader { return environmentLoader{} }

func (environmentLoader) Gmail() (config.Gmail, error) {
	value, err := coreannotation.ConfigurationFromEnv[config.Gmail]()
	if err != nil {
		return config.Gmail{}, errors.New(errorconstants.GMAILOAUTHConfigurationMissingMessage)
	}
	if !validCallback(value.RedirectURI, "gmail") {
		return config.Gmail{}, errors.New(errorconstants.GMAILRedirectURIMustUseTheConnectionsOAUTHCallbackPathOverHTTPSMessage)
	}
	return value, nil
}

func (environmentLoader) Outlook() (config.Outlook, error) {
	value, err := coreannotation.ConfigurationFromEnv[config.Outlook]()
	if err != nil {
		return config.Outlook{}, errors.New(errorconstants.OUTLOOKOAUTHConfigurationMissingMessage)
	}
	if !validCallback(value.RedirectURI, "outlook") {
		return config.Outlook{}, errors.New(errorconstants.OUTLOOKRedirectURIMustUseTheConnectionsOAUTHCallbackPathOverHTTPSMessage)
	}
	if strings.ContainsAny(value.Tenant, "/?#\\ \t\r\n") {
		return config.Outlook{}, errors.New(errorconstants.InvalidOUTLOOKTenantMessage)
	}
	return value, nil
}

func (environmentLoader) GmailPush() config.GmailPush {
	return config.GmailPush{
		Topic:          strings.TrimSpace(os.Getenv(configconstants.GmailPubSubTopic)),
		Audience:       strings.TrimSpace(os.Getenv(configconstants.GmailPubSubAudience)),
		ServiceAccount: strings.TrimSpace(os.Getenv(configconstants.GmailPubSubServiceAccount)),
	}
}

func (environmentLoader) CredentialKey() ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(os.Getenv(configconstants.IntegrationEncryptionKey))
	if err != nil || len(key) != 32 {
		return nil, errors.New(errorconstants.IntegrationEncryptionKeyMustBeBase64Encoded32BytesMessage)
	}
	return key, nil
}

func secureRedirect(uri string) bool {
	return strings.HasPrefix(uri, configconstants.HTTPScheme) || strings.HasPrefix(uri, configconstants.LocalhostHTTPPrefix)
}

// validCallback prevents an obsolete provider redirect from being configured
// while the HTTP router only exposes the new canonical connections endpoint.
func validCallback(raw, provider string) bool {
	if !secureRedirect(raw) {
		return false
	}
	uri, err := url.Parse(raw)
	if err != nil || uri.User != nil || uri.Hostname() == "" || uri.RawQuery != "" || uri.Fragment != "" {
		return false
	}
	expectedPath := ""
	switch strings.ToUpper(provider) {
	case providerconstants.Gmail:
		expectedPath = integrationconstants.OAuthPublicGmailCallbackPath
	case providerconstants.Outlook:
		expectedPath = integrationconstants.OAuthPublicOutlookCallbackPath
	}
	return expectedPath != "" && uri.Path == expectedPath
}
