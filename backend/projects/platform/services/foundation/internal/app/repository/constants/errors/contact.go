package errors

import "errors"

var ErrContactAlreadyExists = errors.New("person contact already belongs to another person")

var ErrContactOwnerMismatch = errors.New("contact collection does not belong to the target person")
