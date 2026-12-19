package main

func checkerSelfTestIdentityPersistenceBoundaryCheckerSelfTestFailed() []string {
	var violations []string
	if identityServicePersistenceSourceViolation("package app\nfunc f(db *gorm.DB) { db.Exec(\"DELETE FROM t\") }") == "" ||
		identityServicePersistenceSourceViolation("package app\nfunc f(uow UnitOfWork) { _ = uow.Run(nil, nil) }") != "" {
		violations = append(violations, "Identity persistence-boundary checker self-test failed")
	}
	return violations
}

func checkerSelfTestConcreteRepositoryImportCheckerSelfTestFailed() []string {
	var violations []string
	if concreteRepositoryImportSourceViolation("package app\nimport _ \"grovehub/services/integration/internal/app/repository/connection/impl\"") == "" ||
		concreteRepositoryImportSourceViolation("package app\nimport _ \"grovehub/services/integration/internal/app/repository/connection\"") != "" {
		violations = append(violations, "concrete repository import checker self-test failed")
	}
	return violations
}

func checkerSelfTestArchitectureCheckerSelfTestDidNotRejectAForeignSchemaSQLFixture() []string {
	var violations []string
	if !negativeForeignSQLFixtureRejected() {
		violations = append(violations, "architecture checker self-test did not reject a foreign-schema SQL fixture")
	}
	return violations
}
