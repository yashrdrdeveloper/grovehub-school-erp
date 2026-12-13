package errorcode

import stderrors "errors"

var (
	ErrAccountNotFound                 = stderrors.New("account not found")
	ErrAccountConflict                 = stderrors.New("account conflict")
	ErrAccountVersionConflict          = stderrors.New("account version conflict")
	ErrAccountEventTransactionRequired = stderrors.New("identity account event requires the business transaction")
	ErrInvalidAssignment               = stderrors.New("invalid account role assignment")
	ErrInvalidApprovalPolicy           = stderrors.New("no valid active approval policy")
	ErrInvalidApprovalRequest          = stderrors.New("invalid approval request")
	ErrInvalidCredentials              = stderrors.New("invalid credentials")
	ErrInvalidRoleDraft                = stderrors.New("invalid role draft")
	ErrInvalidRoleID                   = stderrors.New("invalid role identifier")
	ErrInvalidRoleVersion              = stderrors.New("invalid role version")
	ErrInvalidRoleSearch               = stderrors.New("invalid role search")
)
