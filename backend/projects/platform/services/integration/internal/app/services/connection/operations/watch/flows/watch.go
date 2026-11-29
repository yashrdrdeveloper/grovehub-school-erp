package flows

import (
	"time"

	"grovehub/services/integration/internal/app/entity"
	"grovehub/services/integration/internal/app/externalService/mail/gmail"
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
	Notification gmail.PushNotification
	Connections  []entity.Connection
}

type Renewal struct {
	Connections []entity.Connection
	Paged       bool
}
