package helpers_test

import (
	"context"
	"encoding/json"

	"grovehub/libs/platform/scope"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	ops "grovehub/services/foundation/internal/app/constants/events"
	changed "grovehub/services/foundation/internal/app/events/producers/person/operations/changed"
	flows "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/flows"
	helpers "grovehub/services/foundation/internal/app/events/producers/person/operations/changed/helpers"
	fixtures "grovehub/services/foundation/internal/resources/tests/helpers/person"
)

// @Testing suite=FoundationPersonEventHelpers
func MessageSpecs() {
	Describe("BuildMessage", func() {
		It("serializes a typed changed event for the transactional outbox", func() {
			next := fixtures.Response()
			message, err := helpers.BuildMessage(fixtures.Execution(context.Background()), flows.Change{Operation: ops.Created, New: &next})
			Expect(err).NotTo(HaveOccurred())
			Expect(message.EventID).NotTo(BeEmpty())
			Expect(message.Topic).To(Equal(changed.ChangedTopic))
			Expect(message.Metadata["event-id"]).To(Equal(message.EventID))
			var payload map[string]any
			Expect(json.Unmarshal(message.Payload, &payload)).To(Succeed())
			Expect(payload["eventType"]).To(Equal(changed.ChangedType))
			Expect(payload["aggregateId"]).To(Equal(next.GID))
			Expect(payload["projectId"]).To(Equal("11111111-1111-4111-8111-111111111111"))
			Expect(message.Metadata["tenant-id"]).To(Equal("test-tenant"))
			Expect(message.Metadata["scope-level"]).To(Equal("TENANT"))
		})
		It("rejects a mutation without verified scope", func() {
			next := fixtures.Response()
			_, err := helpers.BuildMessage(context.Background(), flows.Change{Operation: ops.Created, New: &next})
			Expect(err).To(MatchError(scope.ErrDenied))
		})
	})
}
