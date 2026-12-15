package auditreplay

import (
	"context"

	infrastructure "grovehub/services/audit/internal/app/accessor/infrastructure"

	"gorm.io/gorm"

	dto "grovehub/services/audit/internal/app/dto/replay"
)

// Options holds operator flags separately from the replay request.
type Options struct {
	Database      string
	AuditDatabase string
	Request       dto.Request
}

// ReplayOperation is the injected execution boundary for the replay command.
type ReplayOperation func(context.Context, *gorm.DB, *gorm.DB, dto.Request) (dto.Result, error)

type ReplaySourceFactory func(*gorm.DB) infrastructure.ReplaySource
