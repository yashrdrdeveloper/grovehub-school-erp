package errors

import stderrors "errors"

var ErrInvalidCredentials = stderrors.New("invalid credentials")
