package helpers

import (
	"bytes"
	"encoding/json"
	"io"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	approval "grovehub/services/identity/internal/app/constants/approval"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	validatorimpl "grovehub/services/identity/internal/app/validators/approval/impl"
)

// NormalizeIntent strictly decodes persisted JSONB through the same typed rules
// as incoming operations, verifies the canonical digest, and returns canonical
// payload bytes for the executor to consume without repeating validation.
func NormalizeIntent(request entity.ApprovalRequest) (entity.ApprovalRequest, error) {
	validator := validatorimpl.New()
	var (
		payload []byte
		digest  string
	)
	switch request.RequestType {
	case approval.AccountLifecycleChange, approval.RoleLifecycleChange:
		var intent dto.LifecycleIntent
		if err := decode(request.Payload, &intent); err != nil {
			return entity.ApprovalRequest{}, err
		}
		input, err := coreannotation.Process(dto.CreateLifecycle{Type: request.RequestType, Intent: intent, Reason: request.Reason, IdempotencyKey: request.IdempotencyKey}, validator.LifecycleRules())
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		payload, digest, err = EncodeIntent(input.Intent)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
	case approval.RolePermissionChange:
		var intent dto.PermissionIntent
		if err := decode(request.Payload, &intent); err != nil {
			return entity.ApprovalRequest{}, err
		}
		input, err := coreannotation.Process(dto.CreatePermissions{Intent: intent, Reason: request.Reason, IdempotencyKey: request.IdempotencyKey}, validator.PermissionRules())
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		payload, digest, err = EncodeIntent(input.Intent)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
	case approval.RoleAssignmentChange:
		var intent dto.AssignmentIntent
		if err := decode(request.Payload, &intent); err != nil {
			return entity.ApprovalRequest{}, err
		}
		input, err := coreannotation.Process(dto.CreateAssignment{Intent: intent, Reason: request.Reason, IdempotencyKey: request.IdempotencyKey}, validator.AssignmentRules())
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		payload, digest, err = EncodeIntent(input.Intent)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
	default:
		return entity.ApprovalRequest{}, repo.ErrInvalid
	}
	if utils.IsNotEqual(digest, request.PayloadSHA256) {
		return entity.ApprovalRequest{}, repo.ErrConflict
	}
	request.Payload = payload
	return request, nil
}

func decode(payload []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return repo.ErrInvalid
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return repo.ErrInvalid
	}
	return nil
}
