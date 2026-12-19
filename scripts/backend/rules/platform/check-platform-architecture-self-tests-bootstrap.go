package main

func checkerSelfTestPhase12DependencyCheckerSelfTestFailed() []string {
	var violations []string
	if !phase12ImportForbidden("shared", "grovehub/services/identity/bootstrap") ||
		phase12ImportForbidden("shared", "grovehub/libs/core/database") ||
		!phase12ImportForbidden("launcher", "grovehub/services/identity/internal/app/bootstrap/impl") ||
		!phase12ImportForbidden("launcher", "grovehub/services/identity/internal") ||
		phase12ImportForbidden("launcher", "grovehub/services/identity/bootstrap") ||
		!phase12ImportForbidden("cmd", "database/sql") ||
		phase12ImportForbidden("cmd", "grovehub/launcher") {
		violations = append(violations, "Phase 12 dependency checker self-test failed")
	}
	return violations
}

func checkerSelfTestBootstrapArchitectureCheckerSelfTestFailed() []string {
	var violations []string
	if len(publicBootstrapViolations("package bootstrap\ntype Runtime = internal.Runtime\nvar New = impl.New")) != 0 ||
		len(publicBootstrapViolations("package bootstrap\nfunc New() { work() }")) == 0 ||
		bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/services/account/impl/account.go", "grovehub/services/identity/internal/app/bootstrap") == "" ||
		bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/bootstrap/impl/bootstrap.go", "grovehub/services/identity/internal/app/bootstrap") != "" {
		violations = append(violations, "bootstrap architecture checker self-test failed")
	}
	return violations
}

func checkerSelfTestBootstrapOwnershipCheckerSelfTestFailed() []string {
	var violations []string
	if bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/bootstrap/impl/bootstrap.go", "grovehub/services/integration/internal/app/bootstrap/impl") == "" ||
		bootstrapDirectoryViolation("backend/projects/platform/services/identity/internal/app/bootstrap/account") == "" ||
		bootstrapDirectoryViolation("backend/projects/platform/services/identity/internal/app/bootstrap/impl/services/account") != "" ||
		bootstrapImportViolation("backend/projects/platform/services/identity/internal/app/services/account/impl/account.go", "grovehub/services/identity/internal/app/services/account/operations/bootstrap/impl") != "" {
		violations = append(violations, "bootstrap ownership checker self-test failed")
	}
	return violations
}
