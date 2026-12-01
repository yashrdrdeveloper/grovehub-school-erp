package constants

import (
	coreerrors "grovehub/libs/core/errors"
)

const ScopedDependenciesRequired = "scoped audit dependencies required"

var (
	DependenciesRequired             = coreerrors.NewDefinition("AUDIT_DEPENDENCIES_REQUIRED", "audit requires PostgreSQL, Infrastructure and access policy")
	DatabaseRequired                 = coreerrors.NewDefinition("AUDIT_DATABASE_REQUIRED", "audit migration requires a database")
	ActivityMigrationRequired        = coreerrors.NewDefinition("AUDIT_ACTIVITY_MIGRATION_REQUIRED", "audit migrations required")
	RejectionMigrationRequired       = coreerrors.NewDefinition("AUDIT_REJECTION_MIGRATION_REQUIRED", "audit rejection migrations required")
	ReceiptMigrationRequired         = coreerrors.NewDefinition("AUDIT_RECEIPT_MIGRATION_REQUIRED", "audit receipt migrations required")
	ProjectActivityMigrationRequired = coreerrors.NewDefinition("AUDIT_PROJECT_ACTIVITY_MIGRATION_REQUIRED", "project activity migration required")
	MutationReceiptMigrationRequired = coreerrors.NewDefinition("AUDIT_MUTATION_RECEIPT_MIGRATION_REQUIRED", "mutation receipt migration required")
	MonitoringFailed                 = coreerrors.NewDefinition("AUDIT_MONITORING_FAILED", "audit monitoring initialization failed")
)
