package main

func checkerSelfTestEventArchitectureCheckerSelfTestFailed() []string {
	var violations []string
	if eventRootIssue("producers", "account", []string{"account.go"}) != "" ||
		eventRootIssue("producers", "account", []string{"producer.go"}) == "" ||
		eventOperationRootIssue("changed", []string{"changed.go"}) != "" ||
		eventOperationRootIssue("changed", []string{"pipeline.go"}) == "" ||
		!eventPayloadOutsideDTO("services/example/internal/app/events/producers/account/account.go", []byte("// @Event topic=x type=x.v1\ntype Changed struct{}")) {
		violations = append(violations, "event architecture checker self-test failed")
	}
	return violations
}

func checkerSelfTestEventResourceAndOperationImplementationCheckerSelfTestFailed() []string {
	var violations []string
	if eventImplementationRootIssue("person", nil) == "" ||
		eventContractSourceViolation([]byte("package person\ntype Producer interface { Publish() error }")) != "" ||
		eventContractSourceViolation([]byte("package person\ntype producer struct{}\nfunc New() {}")) == "" ||
		!eventFilesystemFixtureRejected() {
		violations = append(violations, "event resource and operation implementation checker self-test failed")
	}
	return violations
}

func checkerSelfTestEventOwnershipDependencyCheckerSelfTestFailed() []string {
	var violations []string
	if !eventPayloadOutsideDTO("services/example/internal/app/events/producers/account/operations/changed/flows/changed.go", []byte("package flows\ntype Event struct { ID string `json:\"id\"` }")) ||
		!eventPayloadOutsideDTO("services/example/internal/app/events/dto/account/events.go", []byte("package dto\ntype Event struct{}")) ||
		eventPayloadOutsideDTO("services/example/internal/app/dto/account/events.go", []byte("package dto\n// @Event topic=x type=x.v1\ntype Event struct{}")) ||
		eventDirectoryIssue("backend/projects/platform/services/audit/internal/app/events/consumers/helpers") != "" ||
		eventDirectoryIssue("backend/projects/platform/services/audit/internal/app/events/identity") == "" ||
		eventImportViolation("backend/projects/platform/services/audit/internal/app/events/consumers/activity/impl/activity.go", "grovehub/services/audit/internal/app/mappers/activity") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/consumers/activity/impl/activity.go", "grovehub/services/audit/internal/app/mappers/activity/impl") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/consumers/activity/impl/activity.go", "grovehub/services/infrastructure/client/messaging") ||
		eventImportViolation("backend/projects/platform/services/infrastructure/internal/app/events/x.go", "github.com/nats-io/nats.go") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/x.go", "github.com/nats-io/nats.go") ||
		!eventImportViolation("backend/projects/platform/services/audit/internal/app/events/x.go", "grovehub/services/identity/internal/app/services/account/impl") {
		violations = append(violations, "event ownership dependency checker self-test failed")
	}
	return violations
}
