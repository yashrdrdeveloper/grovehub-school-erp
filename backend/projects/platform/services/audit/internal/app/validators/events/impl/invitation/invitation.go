package invitation

import (
	"regexp"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	eventtypes "grovehub/services/audit/internal/app/constants/events"
	client "grovehub/services/audit/internal/app/dto/producer"
	"grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/helpers"
)

var tokenPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,79}$`)

func Invitation(raw []byte) (coreevents.Envelope[client.InvitationEvent], error) {
	event, err := helpers.DecodeEnvelope[client.InvitationEvent](raw, eventtypes.InvitationDelivery)
	if err != nil {
		return event, err
	}

	data := event.Data
	// Audit checks structural integrity only. Identity owns the lifecycle
	// rules; consumption and replay require its bound producer provenance.
	if data.TenantID == "" || strings.TrimSpace(data.TenantID) != data.TenantID ||
		len(data.TenantID) > 128 || utils.IsInvalidUUID(data.AccountID) ||
		data.Attempt < 0 || !tokenPattern.MatchString(data.Purpose) ||
		!tokenPattern.MatchString(data.Operation) ||
		(data.Reason != "" && !tokenPattern.MatchString(data.Reason)) ||
		(data.NextAttemptAt != nil && data.NextAttemptAt.IsZero()) {
		return event, events.ErrInvalidEvent
	}

	return event, nil
}
