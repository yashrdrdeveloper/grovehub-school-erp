package publish

import (
	"context"
	inframessaging "grovehub/services/infrastructure/client/messaging"
)

type PublishOperation interface {
	Publish(context.Context, string, []byte, map[string]string) error
	PublishWithOptions(context.Context, string, []byte, map[string]string, inframessaging.PublishOptions) error
}
