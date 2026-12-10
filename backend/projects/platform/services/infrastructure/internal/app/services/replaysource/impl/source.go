package impl

import (
	"grovehub/services/infrastructure/internal/app/repository/messaging"
	"grovehub/services/infrastructure/internal/app/services/replaysource"
	"grovehub/services/infrastructure/internal/app/services/replaysource/operations/published"
)

type source struct{ *published.PublishedOperation }

var _ replaysource.Source = (*source)(nil)

func New(repository messaging.Repository) replaysource.Source {
	return &source{PublishedOperation: published.New(repository)}
}
