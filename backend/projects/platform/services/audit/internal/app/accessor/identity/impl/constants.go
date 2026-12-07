package impl

import "errors"

const PermissionRegistrarUnavailableMessage = "Identity permission registrar is unavailable"

var ErrPermissionRegistrarUnavailable = errors.New(PermissionRegistrarUnavailableMessage)
