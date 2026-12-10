package impl

import (
	connectionrepo "grovehub/services/integration/internal/app/repository/connection"
	connectionimpl "grovehub/services/integration/internal/app/repository/connection/impl"
	watchrepo "grovehub/services/integration/internal/app/repository/webhooksubscription"
	watchimpl "grovehub/services/integration/internal/app/repository/webhooksubscription/impl"
)

func (b *builder) newRepository() (connectionrepo.ConnectionRepository, watchrepo.WatchRepository) {
	return connectionimpl.NewConnectionRepository(b.db), watchimpl.NewWatchRepository(b.db)
}
