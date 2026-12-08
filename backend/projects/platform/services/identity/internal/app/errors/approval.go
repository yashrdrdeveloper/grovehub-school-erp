package errors

import stderrors "errors"

var (
	ErrInvalidApprovalPolicy  = stderrors.New("no valid active approval policy")
	ErrInvalidApprovalRequest = stderrors.New("invalid approval request")
)
