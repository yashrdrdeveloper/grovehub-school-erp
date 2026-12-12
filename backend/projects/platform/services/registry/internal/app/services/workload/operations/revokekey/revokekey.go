package revokekey

import (
	"context"
)

type RevokeKeyOperation interface {
	RevokeKey(ctx context.Context, workloadID, keyID string) error
}
