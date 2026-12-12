package eventstore

import (
	enqueue "grovehub/services/infrastructure/internal/app/services/eventstore/operations/enqueue"
)

type Store interface{ enqueue.EnqueueOperation }
