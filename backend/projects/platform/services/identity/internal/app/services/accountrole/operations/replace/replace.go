package replace

import (
	"context"
	"grovehub/services/identity/internal/app/repository/accountrole"
)

type Operation interface {
	Execute(context.Context, accountrole.Replacement) (accountrole.Assignment, error)
}
