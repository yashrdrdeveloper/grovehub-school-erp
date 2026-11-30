package constants

import "errors"

const (
	MaxTenantBytes        = 128
	MaxOperatorLabelBytes = 128
)

var ErrInvalid = errors.New("invalid replay request or event outside scope")
