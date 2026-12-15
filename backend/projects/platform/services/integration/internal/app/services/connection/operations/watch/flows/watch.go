package flows

import (
	"time"

	mailcapability "grovehub/services/integration/internal/app/adapters/mail"
	"grovehub/services/integration/internal/app/entity"
)

type Watch struct {
	TenantID   string
	ID         string
	Connection entity.Connection
	Generation int64
	HistoryID  string
	Expiration time.Time
}

type Push struct {
	Notification mailcapability.PushNotification
	Connections  []entity.Connection
}

type Renewal struct {
	Connections []entity.Connection
	Paged       bool
}
