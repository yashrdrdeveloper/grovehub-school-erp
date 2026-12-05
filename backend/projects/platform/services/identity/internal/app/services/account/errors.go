package account

import "errors"

// ErrInvalidStatusTransition identifies an unsupported account lifecycle change.
var ErrInvalidStatusTransition = errors.New("invalid account status transition")
