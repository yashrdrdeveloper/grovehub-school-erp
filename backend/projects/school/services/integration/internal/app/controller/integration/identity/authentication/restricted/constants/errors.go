package constants

import "net/http"

import coreerrors "grovehub/libs/core/errors"

var InvalidRequest = coreerrors.NewDefinition("integration.identity.invalid_request", "Invalid login request", http.StatusBadRequest)
var OperationFailed = coreerrors.NewDefinition("integration.identity.login_failed", "Identity login failed", http.StatusInternalServerError)
