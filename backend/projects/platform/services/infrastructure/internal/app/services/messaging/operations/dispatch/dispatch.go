package dispatch

import (
	"context"
	"time"
)

type Operation interface {
	Run(context.Context, time.Duration)
}
