package activate

import (
	"context"
	"grovehub/services/identity/client/projectcatalog"
)

type Activation interface {
	Activate(context.Context, projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error)
}
