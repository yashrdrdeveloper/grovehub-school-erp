package helpers

import (
	"errors"
	"net/http"

	coreerrors "grovehub/libs/core/errors"
	corehttp "grovehub/libs/core/http"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	providercontracts "grovehub/services/integration/internal/app/providers/contracts"
)

// MapServiceError translates Integration's stable service and provider errors
// into typed Core errors, allowing the shared REST pipeline to preserve its
// normal error classification without depending on concrete implementations.
func MapServiceError(err error) error {
	if err == nil {
		return nil
	}
	status, definition := serviceFailure(err)
	typed := coreerrors.NewDefinition(definition.Code(), definition.Message(), status)
	return coreerrors.Wrap(typed, err)
}

func WriteServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var appError *coreerrors.Error
	if mapped := MapServiceError(err); errors.As(mapped, &appError) {
		_ = corehttp.WriteErrorContext(r.Context(), w, appError.Definition().HTTPStatus(), appError.Definition())
		return
	}
	WriteError(w, r, http.StatusInternalServerError, integrationerrors.Failed)
}

func serviceFailure(err error) (int, coreerrors.Definition) {
	var providerError *providercontracts.Error
	if errors.As(err, &providerError) {
		status := providerError.HTTPStatus
		switch status {
		case http.StatusBadRequest:
			return status, integrationerrors.Invalid
		case http.StatusUnauthorized, http.StatusForbidden:
			return status, integrationerrors.Forbidden
		case http.StatusNotFound:
			return status, integrationerrors.NotFound
		case http.StatusConflict:
			return status, integrationerrors.NotReady
		default:
			return status, integrationerrors.Failed
		}
	}
	switch {
	case errors.Is(err, integrationerrors.ErrConnectionNotFound):
		return http.StatusNotFound, integrationerrors.NotFound
	case errors.Is(err, integrationerrors.ErrInvalidConnection),
		errors.Is(err, integrationerrors.ErrInvalidActionInput),
		errors.Is(err, integrationerrors.ErrUnknownProvider),
		errors.Is(err, integrationerrors.ErrOAuthInvalid):
		return http.StatusBadRequest, integrationerrors.Invalid
	case errors.Is(err, integrationerrors.ErrForbidden):
		return http.StatusForbidden, integrationerrors.Forbidden
	case errors.Is(err, integrationerrors.ErrUnsupportedAction):
		return http.StatusNotImplemented, integrationerrors.NotReady
	case errors.Is(err, integrationerrors.ErrProviderUnavailable),
		errors.Is(err, integrationerrors.ErrPushUnavailable):
		return http.StatusServiceUnavailable, integrationerrors.NotReady
	case errors.Is(err, integrationerrors.ErrConnectionInactive):
		return http.StatusConflict, integrationerrors.NotReady
	case errors.Is(err, integrationerrors.ErrOAuthUnavailable),
		errors.Is(err, integrationerrors.ErrConnectionNotReady):
		return http.StatusNotImplemented, integrationerrors.NotReady
	default:
		return http.StatusInternalServerError, integrationerrors.Failed
	}
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, definition coreerrors.Definition) {
	_ = corehttp.WriteErrorContext(r.Context(), w, status, definition)
}
