package revokegrant

import (
	"context"
)

type RevokeGrantOperation interface {
	RevokeGrant(ctx context.Context, workloadID, grantID string) error
}
