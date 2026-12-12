package impl_test

import (
	"testing"

	serviceimpl "grovehub/services/infrastructure/internal/app/services/messaging/impl"
	"grovehub/services/infrastructure/internal/app/services/messaging/strategies"
)

func TestNewMessagingServiceRejectsUnavailableRegistryProvider(t *testing.T) {
	if _, err := serviceimpl.NewMessagingService("nats", nil, nil); err == nil {
		t.Fatal("Messaging accepted a missing provider registry")
	}
	registry := strategies.NewRegistry[strategies.Strategy]()
	registry.Register("nats", nil)
	if _, err := serviceimpl.NewMessagingService("nats", registry, nil); err == nil {
		t.Fatal("Messaging accepted a missing provider")
	}
}

func TestMessagingServiceCloseRejectsMissingProvider(t *testing.T) {
	if err := (&serviceimpl.MessagingService{}).Close(); err == nil {
		t.Fatal("Close accepted a missing provider")
	}
}
