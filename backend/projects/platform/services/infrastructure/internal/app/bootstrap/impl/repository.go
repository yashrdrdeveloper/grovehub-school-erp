package impl

import (
	repository "grovehub/services/infrastructure/internal/app/repository/messaging"
	repositoryimpl "grovehub/services/infrastructure/internal/app/repository/messaging/impl"
)

func (b *builder) newRepository() repository.Repository {
	return repositoryimpl.New(b.db)
}
