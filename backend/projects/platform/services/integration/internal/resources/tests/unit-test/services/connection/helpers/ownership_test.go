package helpers_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/session"
	integrationerrors "grovehub/services/integration/internal/app/constants/error"
	connectionhelpers "grovehub/services/integration/internal/app/services/connection/helpers"
)

func TestRequireActorOwnsConnection(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ctx      context.Context
		ownerGID string
		wantErr  bool
	}{
		{"trusted internal caller", context.Background(), "owner", false},
		{"matching actor", session.WithPrincipal(context.Background(), session.Principal{AccountID: "account", SessionID: "session", PersonGID: "owner"}), "owner", false},
		{"different actor", session.WithPrincipal(context.Background(), session.Principal{AccountID: "account", SessionID: "session", PersonGID: "other"}), "owner", true},
		{"empty owner", session.WithPrincipal(context.Background(), session.Principal{AccountID: "account", SessionID: "session", PersonGID: "owner"}), "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := connectionhelpers.RequireActorOwnsConnection(tc.ctx, tc.ownerGID)
			if tc.wantErr && !errors.Is(err, integrationerrors.ErrConnectionNotFound) {
				t.Fatalf("expected scoped not-found, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected ownership error: %v", err)
			}
		})
	}
}
