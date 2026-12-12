package impl

import (
	bootstrapadmin "grovehub/services/identity/internal/app/services/bootstrapadmin"
	"grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision"
)

type Service struct{ provision.Operation }

var _ bootstrapadmin.Service = (*Service)(nil)

func New(operation provision.Operation) bootstrapadmin.Service {
	return &Service{Operation: operation}
}
