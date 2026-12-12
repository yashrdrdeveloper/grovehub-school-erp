package rbac_test

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"

	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	coresearch "grovehub/libs/core/search"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	searchfield "grovehub/services/identity/internal/app/constants/search"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	accountdto "grovehub/services/identity/internal/app/dto/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountread "grovehub/services/identity/internal/app/repository/account/impl"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	featureimpl "grovehub/services/identity/internal/app/repository/feature/impl"
	permissionimpl "grovehub/services/identity/internal/app/repository/permission/impl"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	roleimpl "grovehub/services/identity/internal/app/repository/role/impl"
	rolepermissionimpl "grovehub/services/identity/internal/app/repository/rolepermission/impl"
	rolepersonaimpl "grovehub/services/identity/internal/app/repository/rolepersona/impl"
	tenantfeatureimpl "grovehub/services/identity/internal/app/repository/tenantfeature/impl"
	tenantrbacreceiptimpl "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/impl"
	assignmentreplaceoperationimpl "grovehub/services/identity/internal/app/services/accountrole/operations/replace/impl"
	assignmentreplaceimpl "grovehub/services/identity/internal/app/services/accountrole/operations/replace/strategies/impl"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	protect "grovehub/services/identity/internal/app/services/authorization/operations/protect/impl"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	provisionimpl "grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/impl"
	provisionstrategyimpl "grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/strategies/impl"
	"grovehub/services/identity/internal/app/services/registry"
	lifecycle "grovehub/services/identity/internal/app/services/role/operations/lifecycle/impl"
	rolepermissions "grovehub/services/identity/internal/app/services/role/operations/permissions/impl"
	advisorylockimpl "grovehub/services/identity/internal/app/transactions/advisorylock/impl"
	accountvalidator "grovehub/services/identity/internal/app/validators/account/impl"
)

func verifyAdministratorGuard(ctx context.Context, db *gorm.DB) {
	const tenant = "guard-school"
	const first = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	const second = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	const grants = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	const assignments = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	catalog := newRegistryService(db)
	_, err := catalog.Register(ctx, registry.Request{Features: []authconstants.FeatureCode{authconstants.RoleManagement}, Permissions: authhelpers.AdministratorRecoveryCapabilities()})
	Expect(err).NotTo(HaveOccurred())
	Expect(db.Exec("UPDATE identity.features SET active = true WHERE code = ?", authconstants.RoleManagement).Error).NotTo(HaveOccurred())
	Expect(db.Exec("UPDATE identity.permissions SET active = true WHERE code IN ?", authhelpers.AdministratorRecoveryCapabilities()).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.tenant_features(tenant_id, feature_id, enabled) SELECT ?, feature_id, true FROM identity.features WHERE code = ?", tenant, authconstants.RoleManagement).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.accounts(account_id, person_gid, tenant_id, email, status) VALUES (?, ?, ?, 'first@guard.test', 'ACTIVE'), (?, ?, ?, 'second@guard.test', 'ACTIVE')", first, first, tenant, second, second, tenant).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.roles(role_id, tenant_id, name, normalized_name, status) VALUES (?, ?, 'Grants', 'grants', 'ACTIVE'), (?, ?, 'Assignments', 'assignments', 'ACTIVE')", grants, tenant, assignments, tenant).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.role_permissions(tenant_id, role_id, permission_id) SELECT ?, ?, permission_id FROM identity.permissions WHERE code = ?", tenant, grants, authconstants.RolePermissionManage).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.role_permissions(tenant_id, role_id, permission_id) SELECT ?, ?, permission_id FROM identity.permissions WHERE code = ?", tenant, assignments, authconstants.AccountRoleAssign).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.account_roles(tenant_id, account_id, role_id, assignment_type) VALUES (?, ?, ?, 'PRIMARY'), (?, ?, ?, 'PRIMARY')", tenant, first, grants, tenant, second, assignments).Error).NotTo(HaveOccurred())
	reader := newAdministratorReader(db)
	locker := newAuthorityLocker(db)
	guard := protect.New(locker, reader)
	count, err := reader.Count(ctx, tenant)
	Expect(err).NotTo(HaveOccurred())
	Expect(count).To(BeZero(), "capabilities across different accounts are not an administrator")
	Expect(guard.Run(ctx, tenant, func(context.Context) error { return nil })).To(MatchError(authority.ErrBootstrapRequired))
	Expect(db.Exec("INSERT INTO identity.account_roles(tenant_id, account_id, role_id, assignment_type) VALUES (?, ?, ?, 'SECONDARY'), (?, ?, ?, 'SECONDARY')", tenant, first, assignments, tenant, second, grants).Error).NotTo(HaveOccurred())
	count, err = reader.Count(ctx, tenant)
	Expect(err).NotTo(HaveOccurred())
	Expect(count).To(Equal(int64(2)))
	outcomes := make(chan error, 2)
	for _, account := range []string{first, second} {
		go func(accountID string) {
			outcomes <- guard.Run(ctx, tenant, func(tx context.Context) error {
				return coredatabase.TransactionDB(tx, db).Exec("UPDATE identity.accounts SET status = 'SUSPENDED' WHERE tenant_id = ? AND account_id = ?", tenant, accountID).Error
			})
		}(account)
	}
	successes := 0
	for range 2 {
		err := <-outcomes
		if err == nil {
			successes++
		} else {
			Expect(err).To(MatchError(authority.ErrLastAdministrator))
		}
	}
	Expect(successes).To(Equal(1))
	count, err = reader.Count(ctx, tenant)
	Expect(err).NotTo(HaveOccurred())
	Expect(count).To(Equal(int64(1)))
	Expect(guard.Run(ctx, tenant, func(tx context.Context) error {
		return coredatabase.TransactionDB(tx, db).Exec("UPDATE identity.tenant_features SET enabled = false WHERE tenant_id = ?", tenant).Error
	})).To(MatchError(authority.ErrLastAdministrator))
	count, err = reader.Count(ctx, tenant)
	Expect(err).NotTo(HaveOccurred())
	Expect(count).To(Equal(int64(1)))
	roles := roleimpl.New(db)
	draft, err := roles.CreateDraft(ctx, rolerepo.Draft{TenantID: tenant, ActorID: first, Name: "Lifecycle fixture"})
	Expect(err).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.role_personas (tenant_id, role_id, persona_code) VALUES (?, ?, ?)", tenant, draft.Role.RoleID, "TEACHER").Error).NotTo(HaveOccurred())
	stateLocker := roleimpl.NewStateLocker(db)
	roleAssignments := accountroleimpl.NewRoleAssignmentCounter(db)
	catalogReader := permissionimpl.NewTenantCatalogReader(db)
	operation := lifecycle.New(guard, stateLocker, roles, roleAssignments, catalogReader, tenantfeatureimpl.NewReader(db), roleimpl.NewLifecycleWriter(db))
	transition := rolerepo.Transition{TenantID: tenant, ActorID: first, RoleID: draft.Role.RoleID, Version: 1, Status: domainconstants.RoleActive}
	_, err = operation.Execute(ctx, transition)
	Expect(err).To(MatchError(rolerepo.ErrNotReady))
	_, err = rolepermissions.New(roles, nil, nil, guard, stateLocker, roleAssignments, catalogReader, rolepermissionimpl.New(db), roleimpl.NewDraftPermissionVersionWriter(db)).ReplaceDraftPermissions(ctx, rolerepo.DraftPermissionUpdate{TenantID: tenant, ActorID: first, RoleID: draft.Role.RoleID, Version: 1, Codes: []authconstants.PermissionCode{authconstants.RolePermissionManage}})
	Expect(err).NotTo(HaveOccurred())
	transition.Version = 2
	active, err := operation.Execute(ctx, transition)
	Expect(err).NotTo(HaveOccurred())
	Expect(active.Role.Status).To(Equal(domainconstants.RoleActive))
	Expect(active.Role.Version).To(Equal(int64(3)))
	_, err = operation.Execute(ctx, transition)
	Expect(err).To(MatchError(rolerepo.ErrVersionConflict))
	transition.Version = 3
	_, err = operation.Execute(ctx, transition)
	Expect(err).To(MatchError(rolerepo.ErrInvalidTransition))
	transition.Status = domainconstants.RoleInactive
	Expect(db.Exec("INSERT INTO identity.account_roles(tenant_id, account_id, role_id, assignment_type) VALUES (?, ?, ?, 'SECONDARY')", tenant, first, transition.RoleID).Error).NotTo(HaveOccurred())
	_, err = operation.Execute(ctx, transition)
	Expect(err).To(MatchError(rolerepo.ErrAssigned))
	Expect(db.Exec("DELETE FROM identity.account_roles WHERE tenant_id = ? AND role_id = ?", tenant, transition.RoleID).Error).NotTo(HaveOccurred())
	inactive, err := operation.Execute(ctx, transition)
	Expect(err).NotTo(HaveOccurred())
	Expect(inactive.Role.Status).To(Equal(domainconstants.RoleInactive))
	Expect(inactive.Role.Version).To(Equal(int64(4)))
	transition.RoleID = grants
	transition.Version = 1
	_, err = operation.Execute(ctx, transition)
	Expect(err).To(MatchError(rolerepo.ErrAssigned))
	assignmentsRepo := accountroleimpl.New(db)
	assignment, err := assignmentsRepo.Find(ctx, tenant, first)
	Expect(err).NotTo(HaveOccurred())
	Expect(assignment.PrimaryRoleID).To(Equal(grants))
	Expect(assignment.SecondaryRoleIDs).To(Equal([]string{assignments}))
	_, err = assignmentsRepo.Find(ctx, "foreign-guard-school", first)
	Expect(err).To(MatchError(accountrolerepo.ErrNotFound))
	candidates, err := assignmentsRepo.Candidates(ctx, tenant, []string{grants, assignments})
	Expect(err).NotTo(HaveOccurred())
	Expect(candidates).To(HaveLen(2))
	_, err = assignmentsRepo.Candidates(ctx, "foreign-guard-school", []string{grants})
	Expect(err).To(MatchError(accountrolerepo.ErrNotFound))
	// Select the sole active administrator after the concurrent suspension test.
	var survivor string
	Expect(db.Raw("SELECT account_id::text FROM identity.accounts WHERE tenant_id = ? AND status = 'ACTIVE'", tenant).Scan(&survivor).Error).NotTo(HaveOccurred())
	before, err := assignmentsRepo.Find(ctx, tenant, survivor)
	Expect(err).NotTo(HaveOccurred())
	replacement := accountrolerepo.Replacement{
		TenantID: tenant, ActorID: survivor, AccountID: survivor, Version: before.Version,
		PrimaryRoleID: before.PrimaryRoleID, SecondaryRoleIDs: []string{},
		RoleVersions: []accountrolerepo.RoleVersion{{RoleID: grants, Version: 1}, {RoleID: assignments, Version: 1}},
	}
	replaceOperation := assignmentreplaceoperationimpl.New(guard, assignmentreplaceimpl.New(accountroleimpl.New(db), accountread.NewAssignmentLocker(db), roleimpl.NewCandidateLocker(db), accountroleimpl.NewAssignmentWriter(db), accountread.NewVersionWriter(db), catalogReader))
	_, err = replaceOperation.Execute(ctx, replacement)
	Expect(err).To(MatchError(authority.ErrLastAdministrator))
	after, err := assignmentsRepo.Find(ctx, tenant, survivor)
	Expect(err).NotTo(HaveOccurred())
	Expect(after).To(Equal(before))
	replacement.PrimaryRoleID = before.SecondaryRoleIDs[0]
	replacement.SecondaryRoleIDs = []string{before.PrimaryRoleID}
	after, err = replaceOperation.Execute(ctx, replacement)
	Expect(err).NotTo(HaveOccurred())
	Expect(after.Version).To(Equal(before.Version + 1))
	Expect(after.PrimaryRoleID).To(Equal(replacement.PrimaryRoleID))
	Expect(after.SecondaryRoleIDs).To(Equal(replacement.SecondaryRoleIDs))
	_, err = replaceOperation.Execute(ctx, replacement)
	Expect(err).To(MatchError(accountrolerepo.ErrVersionConflict))
	replacement.Version = after.Version
	unchanged, err := replaceOperation.Execute(ctx, replacement)
	Expect(err).NotTo(HaveOccurred())
	Expect(unchanged.Version).To(Equal(after.Version))
	replacement.RoleVersions[0].Version = 99
	_, err = replaceOperation.Execute(ctx, replacement)
	Expect(err).To(MatchError(accountrolerepo.ErrVersionConflict))
	// Initial provisioning replaces the removed legacy persona backfill.
	const legacyTenant = "77777777-7777-4777-8777-777777777777"
	const legacyAccount = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	Expect(db.Exec("INSERT INTO identity.accounts(account_id, person_gid, tenant_id, email, status) VALUES (?, ?, ?, 'provision@guard.test', 'ACTIVE')", legacyAccount, legacyAccount, legacyTenant).Error).NotTo(HaveOccurred())
	readiness := newRBACReadiness(db)
	Expect(readiness.Require(ctx, legacyTenant)).To(MatchError(rbacprovision.ErrNotReady))
	provisionStrategy := provisionstrategyimpl.New(advisorylockimpl.New(db), reader, featureimpl.New(db), permissionimpl.New(db), catalogReader, tenantfeatureimpl.New(db), roleimpl.NewProvisioningRepository(db), rolepersonaimpl.New(db), rolepermissionimpl.NewProvisioningRepository(db), accountroleimpl.NewProvisioningRepository(db), accountread.NewVersionWriter(db), accountread.NewProvisioningLocker(db), accountroleimpl.NewTenantCounter(db), roleimpl.NewTenantCounter(db), tenantrbacreceiptimpl.New(db), tenantrbacreceiptimpl.NewReader(db))
	provisioner := provisionimpl.New(coredatabase.NewUnitOfWork(db), provisionStrategy)
	manifest := rbacprovision.Manifest{
		TenantID:       legacyTenant,
		Administrators: []rbacprovision.Administrator{{AccountID: legacyAccount, Version: 2}},
		Permissions:    authhelpers.AdministratorRecoveryCapabilities(),
	}
	const digest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	_, err = provisioner.Apply(ctx, manifest, first, digest)
	Expect(err).To(MatchError(rbacprovision.ErrConflict))
	Expect(readiness.Require(ctx, legacyTenant)).To(MatchError(rbacprovision.ErrNotReady))
	manifest.Administrators[0].Version = 1
	provisioned, err := provisioner.Apply(ctx, manifest, first, digest)
	Expect(err).NotTo(HaveOccurred())
	Expect(provisioned.ReceiptID).NotTo(BeEmpty())
	Expect(provisioned.Administrators).To(Equal(1))
	Expect(provisioned.Permissions).To(Equal(len(manifest.Permissions)))
	Expect(readiness.Require(ctx, legacyTenant)).To(Succeed())
	_, err = provisioner.Apply(ctx, manifest, first, digest)
	Expect(err).To(MatchError(rbacprovision.ErrConflict))
	migrated, err := assignmentsRepo.Find(ctx, legacyTenant, legacyAccount)
	Expect(err).NotTo(HaveOccurred())
	Expect(migrated.PrimaryRoleID).To(Equal(provisioned.RoleID))
	Expect(migrated.Version).To(Equal(int64(2)))
	count, err = reader.Count(ctx, legacyTenant)
	Expect(err).NotTo(HaveOccurred())
	Expect(count).To(Equal(int64(1)))
	normalized := accountread.New(db)
	projected, err := normalized.FindByID(ctx, legacyAccount)
	Expect(err).NotTo(HaveOccurred())
	Expect(projected.PrimaryRoleID).NotTo(BeNil())
	Expect(*projected.PrimaryRoleID).To(Equal(provisioned.RoleID))
	query, err := accountvalidator.New().Search(coresearch.Request{
		Filters:  []coresearch.Filter{{Field: searchfield.PrimaryRoleID, Operator: coresearch.OperatorEquals, Values: []string{provisioned.RoleID}}},
		PageInfo: coresearch.PageRequest{PageNumber: 1, RowSize: 25},
	})
	Expect(err).NotTo(HaveOccurred())
	page, err := normalized.Search(ctx, legacyTenant, query)
	Expect(err).NotTo(HaveOccurred())
	Expect(page.Items).To(HaveLen(1))
	Expect(*page.Items[0].PrimaryRoleID).To(Equal(provisioned.RoleID))
	Expect(*page.TotalRecords).To(Equal(int64(1)))
	page, err = normalized.Search(ctx, tenant, query)
	Expect(err).NotTo(HaveOccurred())
	Expect(page.Items).To(BeEmpty())
	catalogRoles, err := roleimpl.NewCatalogReader(db).ListActive(ctx, legacyTenant)
	Expect(err).NotTo(HaveOccurred())
	Expect(catalogRoles).To(Equal([]accountdto.Role{{ID: provisioned.RoleID, Name: "Tenant administrator"}}))
	Expect(readiness.Require(ctx, tenant)).To(MatchError(rbacprovision.ErrNotReady))
	statusWriter := accountread.NewStatusWriter(db)
	change := accountrepo.StatusChange{TenantID: legacyTenant, AccountID: legacyAccount, Version: projected.Version, Before: domainconstants.Active, After: domainconstants.Suspended, UpdatedAt: time.Now().UTC()}
	Expect(guard.Run(ctx, legacyTenant, func(tx context.Context) error {
		return statusWriter.ChangeStatus(tx, change)
	})).To(MatchError(authority.ErrLastAdministrator))
	preserved, err := normalized.FindByID(ctx, legacyAccount)
	Expect(err).NotTo(HaveOccurred())
	Expect(preserved.Status).To(Equal(domainconstants.Active))
	Expect(preserved.Version).To(Equal(projected.Version))
	Expect(preserved.PrimaryRoleID).To(Equal(projected.PrimaryRoleID))
	change.Version++
	Expect(statusWriter.ChangeStatus(ctx, change)).To(MatchError(accountrepo.ErrVersionConflict))
	count, err = reader.Count(ctx, "foreign-guard-school")
	Expect(err).NotTo(HaveOccurred())
	Expect(count).To(BeZero())
}
