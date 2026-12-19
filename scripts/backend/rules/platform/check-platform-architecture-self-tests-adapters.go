package main

func checkerSelfTestAdapterArchitectureCheckerSelfTestFailed() []string {
	var violations []string
	if adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/services/mail/impl/mail.go", "github.com/nats-io/nats.go") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/services/mail/impl/mail.go", "grovehub/services/infrastructure/internal/app/adapters/messaging/nats") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/services/connection/impl/connection.go", "grovehub/services/integration/internal/app/adapters/mail/gmail") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/integration/internal/app/adapters/mail/gmail/impl/mail.go", "grovehub/services/integration/internal/app/repository/connection") == "" ||
		adapterImportSourceViolation("backend/projects/platform/services/infrastructure/internal/app/adapters/messaging/nats/impl/messaging.go", "github.com/nats-io/nats.go") != "" ||
		adapterDirectorySourceViolation("backend/projects/platform/services/identity/internal/app/providers") == "" ||
		adapterDirectorySourceViolation("backend/projects/platform/services/integration/internal/app/adapters/mail/gmail/impl") != "" {
		violations = append(violations, "adapter architecture checker self-test failed")
	}
	return violations
}
