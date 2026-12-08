package errors

import stderrors "errors"

var ErrInvalidMail = stderrors.New("invalid mail input")
