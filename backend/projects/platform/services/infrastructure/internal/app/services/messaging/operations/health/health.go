package health

import "context"

type HealthOperation interface {
	Health(context.Context) error
}
