package helpers

import (
	"regexp"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/registry/internal/app/constants/domain"
	errorconstants "grovehub/services/registry/internal/app/constants/error"
)

var identifierPattern = regexp.MustCompile(domainconstants.RegistryIdentifierPattern)
var keyIdentifierPattern = regexp.MustCompile(domainconstants.RegistryKeyIdentifierPattern)

// ValidateID enforces Registry's canonical, nonzero UUID representation.
func ValidateID(value string) error {
	if utils.ValidateUUID(value) != nil {
		return coreerrors.NewError(errorconstants.Invalid)
	}
	return nil
}

// ValidateIdentifier checks the shared Registry identifier grammar used by
// workload identities and authorization capabilities.
func ValidateIdentifier(value string) error {
	if !identifierPattern.MatchString(value) {
		return coreerrors.NewError(errorconstants.Invalid)
	}
	return nil
}

// ValidateKeyID checks the key identifier grammar shared by Registry's
// workload key operations and outgoing authorization client.
func ValidateKeyID(value string) error {
	if !keyIdentifierPattern.MatchString(value) {
		return coreerrors.NewError(errorconstants.Invalid)
	}
	return nil
}
