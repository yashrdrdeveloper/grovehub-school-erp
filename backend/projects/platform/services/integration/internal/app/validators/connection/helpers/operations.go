package helpers

import (
	"strings"

	connectionconstants "grovehub/services/integration/internal/app/constants/domain"
	errorcode "grovehub/services/integration/internal/app/constants/error"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	"grovehub/services/integration/internal/app/validators/connection"
)

func ValidatePair(input connection.PairInput) error {
	if !ValidTenantID(input.TenantID) || !ValidID(input.ResourceID) {
		return errorcode.ErrInvalidConnection
	}
	return nil
}

func ValidateCreate(input connection.CreateInput) error {
	if !ValidTenantID(input.TenantID) || !ValidID(input.Request.OwnerGID) {
		return errorcode.ErrInvalidConnection
	}
	return nil
}

func NormalizeTest(input connection.TestInput) (connection.TestInput, error) {
	input.Direction = strings.ToUpper(strings.TrimSpace(input.Direction))
	return input, nil
}

func ValidateTest(input connection.TestInput) error {
	if !ValidTenantID(input.TenantID) || !ValidID(input.ResourceID) ||
		(input.Direction != connectionconstants.DirectionInbound && input.Direction != connectionconstants.DirectionOutbound) {
		return errorcode.ErrInvalidConnection
	}
	return nil
}

func ValidateFinishOAuth(input connection.OAuthFinishInput) error {
	if input.Code == "" || len(input.State) < 40 {
		return errorcode.ErrOAuthInvalid
	}
	return nil
}

func NormalizeAction(input connection.ActionInput) (connection.ActionInput, error) {
	input.Action = providerdto.Action(strings.TrimSpace(string(input.Action)))
	return input, nil
}

func ValidateAction(input connection.ActionInput) error {
	value := string(input.Action)
	if !ValidTenantID(input.TenantID) || !ValidID(input.ResourceID) || value == "" || len(value) > 100 {
		return errorcode.ErrInvalidConnection
	}
	return nil
}
