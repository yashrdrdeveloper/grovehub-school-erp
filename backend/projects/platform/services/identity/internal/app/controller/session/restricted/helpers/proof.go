package helpers

import (
	"net/http"
	"strings"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/controller/constants"
)

// ConsumeProof accepts exactly one bounded proof and removes it from the request.
func ConsumeProof(request *http.Request) (string, error) {
	values := request.Header.Values(constants.ProofHeader)
	if utils.IsNotEqual(len(values), 1) || utils.IsEmpty(values[0]) ||
		len(values[0]) > constants.MaxProofBytes || strings.ContainsAny(values[0], constants.InvalidProofCharacters) {
		return "", scope.ErrDenied
	}
	proof := values[0]
	request.Header.Del(constants.ProofHeader)
	return proof, nil
}
