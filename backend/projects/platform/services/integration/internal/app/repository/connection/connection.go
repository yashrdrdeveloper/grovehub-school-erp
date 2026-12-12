package connection

import (
	"context"
	"errors"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	"grovehub/services/integration/internal/app/entity"
	"time"
)

var (
	ErrConnectionNotFound = integrationerrors.ErrConnectionNotFound
	ErrOAuthStateInvalid  = errors.New("oauth state invalid or expired")
)

// @Repository entity=Connection
type ConnectionRepository interface {
	Create(ctx context.Context, connection entity.Connection) error
	Get(ctx context.Context, tenantID, id string) (entity.Connection, error)
	GetByID(ctx context.Context, id string) (entity.Connection, error)
	List(ctx context.Context, tenantID, ownerGID string) ([]entity.Connection, error)
	Disconnect(ctx context.Context, tenantID, id string) (entity.Connection, bool, error)
	Activate(ctx context.Context, connectionID, provider, externalID string) error
	UpdateTestSummary(ctx context.Context, connectionID, status string, completedAt time.Time) error
}
