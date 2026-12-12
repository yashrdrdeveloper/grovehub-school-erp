package connection

import (
	"grovehub/services/integration/internal/app/services/connection/operations/action"
	"grovehub/services/integration/internal/app/services/connection/operations/create"
	"grovehub/services/integration/internal/app/services/connection/operations/disconnect"
	"grovehub/services/integration/internal/app/services/connection/operations/get"
	"grovehub/services/integration/internal/app/services/connection/operations/list"
	"grovehub/services/integration/internal/app/services/connection/operations/oauth"
	"grovehub/services/integration/internal/app/services/connection/operations/sendmail"
	"grovehub/services/integration/internal/app/services/connection/operations/test"
	"grovehub/services/integration/internal/app/services/connection/operations/watch"
)

// ConnectionService owns provider connectivity and offers provider capabilities.
// It never persists email messages, threads, or consumer synchronization cursors.
type ConnectionService interface {
	create.CreateOperation
	get.GetOperation
	list.ListOperation
	disconnect.DisconnectOperation
	oauth.OAuthOperation
	test.TestOperation
	watch.WatchOperation
	action.ActionOperation
	sendmail.SendMailOperation
}
