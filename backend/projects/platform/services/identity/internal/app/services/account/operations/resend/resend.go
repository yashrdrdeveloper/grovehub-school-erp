package resend

import "context"

type Operation interface {
	Resend(context.Context, string) error
}
