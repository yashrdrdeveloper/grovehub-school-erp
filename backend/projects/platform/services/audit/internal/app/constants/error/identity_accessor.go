package errorcode

import "errors"

const IdentityPermissionRegistrarUnavailableMessage = "Identity permission registrar is unavailable"

var ErrIdentityPermissionRegistrarUnavailable = errors.New(IdentityPermissionRegistrarUnavailableMessage)
