package helpers

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/lifecycle"
	"grovehub/services/identity/internal/app/constants/permission"
	dto "grovehub/services/identity/internal/app/dto/approval"
	repo "grovehub/services/identity/internal/app/repository/approval"
	policyvalidation "grovehub/services/identity/internal/app/validators/approval"
)

func NormalizeID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return "", repo.ErrInvalid
	}
	return id.String(), nil
}

func NormalizeLifecycle(request dto.CreateLifecycle) (dto.CreateLifecycle, permission.Code, []byte, string, error) {
	target, err := NormalizeID(request.Intent.TargetID)
	if err != nil || request.Intent.Version < 1 {
		return dto.CreateLifecycle{}, "", nil, "", repo.ErrInvalid
	}
	request.Intent.TargetID = target
	request.Reason, err = NormalizeReason(request.Reason, request.IdempotencyKey)
	if err != nil {
		return dto.CreateLifecycle{}, "", nil, "", err
	}
	code, known := LifecyclePermission(request.Type, request.Intent.Action)
	if !known {
		return dto.CreateLifecycle{}, "", nil, "", repo.ErrInvalid
	}
	payload, digest, err := EncodeIntent(request.Intent)
	if err != nil {
		return dto.CreateLifecycle{}, "", nil, "", err
	}
	return request, code, payload, digest, nil
}

func LifecyclePermission(kind approval.RequestType, action string) (permission.Code, bool) {
	switch kind {
	case approval.AccountLifecycleChange:
		switch action {
		case lifecycle.Suspend:
			return permission.AccountSuspend, true
		case lifecycle.Activate:
			return permission.AccountActivate, true
		case lifecycle.Deactivate:
			return permission.AccountDeactivate, true
		}
	case approval.RoleLifecycleChange:
		switch action {
		case lifecycle.Activate:
			return permission.RoleUpdate, true
		case lifecycle.Deactivate:
			return permission.RoleDeactivate, true
		}
	}
	return "", false
}

func validText(value string, limit int) bool {
	return strings.TrimSpace(value) != "" && utf8.ValidString(value) && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= limit
}

// ValidatePolicy delegates to the shared policy validation rules.
func ValidatePolicy(policy repo.Policy) error {
	return policyvalidation.ValidatePolicy(policy)
}
