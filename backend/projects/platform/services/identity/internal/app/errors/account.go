package errors

import stderrors "errors"

var (
	ErrAccountNotFound        = stderrors.New("account not found")
	ErrAccountConflict        = stderrors.New("account conflict")
	ErrAccountVersionConflict = stderrors.New("account version conflict")
)
