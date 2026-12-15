package rbac_test

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	identityevents "grovehub/services/identity/internal/resources/tests/helpers/identityevents"
	"net/url"
	"sync/atomic"
	"time"

	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	infrastructureaccessor "grovehub/services/identity/internal/app/accessor/infrastructure/impl"
	approvalbootstrap "grovehub/services/identity/internal/app/bootstrap/impl/services/approval"
	authimpl "grovehub/services/identity/internal/app/bootstrap/impl/services/authorization"
	"grovehub/services/identity/internal/app/config"
	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	assignmentdto "grovehub/services/identity/internal/app/dto/accountrole"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	accountproducer "grovehub/services/identity/internal/app/events/producers/account/impl"
	accountchangedimpl "grovehub/services/identity/internal/app/events/producers/account/operations/changed/impl"
	approvalproducer "grovehub/services/identity/internal/app/events/producers/approval/impl"
	approvaloperation "grovehub/services/identity/internal/app/events/producers/approval/operations/changed/impl"
	resourceproducer "grovehub/services/identity/internal/app/events/producers/resource/impl"
	resourceoperation "grovehub/services/identity/internal/app/events/producers/resource/operations/changed/impl"
	accountmapperimpl "grovehub/services/identity/internal/app/mappers/account/impl"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval/impl"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	assignmentrepo "grovehub/services/identity/internal/app/repository/accountrole"
	assignmentimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	approvaldecisionimpl "grovehub/services/identity/internal/app/repository/approvaldecision/impl"
	approvalrepo "grovehub/services/identity/internal/app/repository/approvalrequest/impl"
	approvalstepimpl "grovehub/services/identity/internal/app/repository/approvalrequeststep/impl"
	mailrepo "grovehub/services/identity/internal/app/repository/invitation/impl"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential/impl"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	tokenimpl "grovehub/services/identity/internal/app/repository/passwordtoken/impl"
	permissionimpl "grovehub/services/identity/internal/app/repository/permission/impl"
	roleimpl "grovehub/services/identity/internal/app/repository/role/impl"
	accountservice "grovehub/services/identity/internal/app/services/account/impl"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	eligibilityimpl "grovehub/services/identity/internal/app/services/account/operations/setup/eligibility/impl"
	setupimpl "grovehub/services/identity/internal/app/services/account/operations/setup/impl"
	setupstatusimpl "grovehub/services/identity/internal/app/services/account/operations/setupstatus/impl"
	replaceoperationimpl "grovehub/services/identity/internal/app/services/accountrole/operations/replace/impl"
	replaceimpl "grovehub/services/identity/internal/app/services/accountrole/operations/replace/strategies/impl"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/execute"
	executebootstrap "grovehub/services/identity/internal/app/services/approval/operations/execute/bootstrap"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	exchangeimpl "grovehub/services/identity/internal/app/services/authentication/operations/exchange/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	protect "grovehub/services/identity/internal/app/services/authorization/operations/protect/impl"
	credentialimpl "grovehub/services/identity/internal/app/services/credential/impl"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
	invitationservice "grovehub/services/identity/internal/app/services/registration/operations/invitation"
	invitationimpl "grovehub/services/identity/internal/app/services/registration/operations/invitation/impl"
	resendimpl "grovehub/services/identity/internal/app/services/registration/operations/resend/impl"
	"grovehub/services/identity/internal/app/services/registry"
	"grovehub/services/identity/internal/app/services/security/principal"
	messaging "grovehub/services/infrastructure/client/messaging"
	integrationclient "grovehub/services/integration/client/connection"
)

func verifyApprovedSetup(ctx context.Context, db *gorm.DB, tenant string, requesterCtx context.Context, reviewerCtx context.Context, roleID string, accountID string, store messaging.EventStore) {
	ctx = scopedSystem(ctx, tenant)
	lookup := testTenantLookup(tenant)
	ctx = schoolgateway.WithTenantStateLookup(ctx, lookup)
	requesterCtx = schoolgateway.WithTenantStateLookup(requesterCtx, lookup)
	reviewerCtx = schoolgateway.WithTenantStateLookup(reviewerCtx, lookup)
	locker := newAuthorityLocker(db)
	guard := protect.New(locker, newAdministratorReader(db))
	readiness := newPolicyReadiness(db, locker)
	accounts := accountimpl.New(db)
	assignments := assignmentimpl.New(db)
	snapshots := newAuthorizationReadModel(db)
	authorizer := authimpl.New(snapshots)
	roles := roleimpl.New(db)
	tokens := tokenimpl.New(db)
	credentials := credentialimpl.New(credentialrepo.New(db))
	cfg := config.Config{EncryptionKey: make([]byte, 32), SetupURL: "https://school.example/set-password"}
	eventStore := infrastructureaccessor.NewEventStore(store)
	audit := identityevents.New(store)
	unit := coredatabase.NewUnitOfWork(db)
	sender := invitationimpl.New(tokens, mailrepo.New(db), cfg, unit, audit)
	approvedInvitations := invitationimpl.NewApproved(accounts, assignments, snapshots, sender)
	approvalEvents := approvalproducer.New(approvaloperation.New(audit, approvalmapper.New()))
	repository := approvalrepo.New(db)
	service, err := approvalbootstrap.New(approvalbootstrap.Dependencies{
		Repository:  repository,
		Locker:      locker,
		Authorizer:  authorizer,
		Snapshots:   snapshots,
		Accounts:    accounts,
		Roles:       roles,
		Assignments: assignments,
		Steps:       approvalstepimpl.New(db),
		Decisions:   approvaldecisionimpl.New(db),
		Events:      approvalEvents,
	})
	Expect(err).NotTo(HaveOccurred())

	before, err := accounts.FindByID(ctx, accountID)
	Expect(err).NotTo(HaveOccurred())
	Expect(eligibility.Require(ctx, before, assignments, snapshots)).To(MatchError(assignmentrepo.ErrIneligible))
	role, err := roles.FindByID(ctx, tenant, roleID)
	Expect(err).NotTo(HaveOccurred())
	pending, err := service.CreateAssignment(requesterCtx, dto.CreateAssignment{Intent: dto.AssignmentIntent{AccountID: accountID, Version: before.Version, PrimaryRoleID: roleID, RoleVersions: []assignmentdto.RoleVersion{{RoleID: roleID, Version: role.Role.Version}}}, Reason: "Initial approved role", IdempotencyKey: "normalized-initial-assignment"})
	Expect(err).NotTo(HaveOccurred())
	approved, err := service.Decide(reviewerCtx, dto.Review{RequestID: pending.RequestID, Version: pending.Version, Decision: kind.Approve})
	Expect(err).NotTo(HaveOccurred())
	effects := execute.Effects{Assignment: replaceoperationimpl.New(guard, replaceimpl.New(assignments, accountimpl.NewAssignmentLocker(db), roleimpl.NewCandidateLocker(db), assignmentimpl.NewAssignmentWriter(db), accountimpl.NewVersionWriter(db), permissionimpl.NewTenantCatalogReader(db))), PendingInvitation: approvedInvitations, Audit: resourceproducer.New(resourceoperation.New(identityevents.New(store))), ApprovalEvents: approvalEvents}
	build := func(effects execute.Effects) approval.Executor {
		return executebootstrap.New(executebootstrap.Dependencies{Repository: repository, Locker: locker, Guard: guard, Readiness: readiness, Authorizer: authorizer, Snapshots: snapshots, Accounts: accounts, Roles: roles, Assignments: assignments, Effects: effects})
	}
	fault := effects
	fault.Audit = resourceproducer.New(resourceoperation.New(identityevents.New(failingOutbox{})))
	_, err = build(fault).Execute(requesterCtx, approved.RequestID, approved.Version)
	Expect(err).To(MatchError(errInjectedOutbox))
	var count int64
	Expect(db.Raw("SELECT count(*) FROM identity.invitations WHERE account_id = ?", accountID).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(BeZero())
	Expect(db.Raw("SELECT count(*) FROM (SELECT event_id, (p#>>'{data,tenantId}') AS tenant_id, (p#>>'{data,accountId}')::uuid AS account_id, (p->>'aggregateId')::uuid AS invitation_id, p#>>'{data,operation}' AS event_type, (p#>>'{data,attempt}')::int AS attempt, p#>>'{data,reason}' AS reason, (p#>>'{data,nextAttemptAt}')::timestamptz AS next_attempt_at, (p->>'occurredAt')::timestamptz AS occurred_at FROM (SELECT event_id,convert_from(payload,'UTF8')::jsonb AS p FROM infrastructure.messaging) m WHERE p->>'eventType' = 'identity.invitation.delivery.changed.v1') a WHERE account_id = ?", accountID).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(BeZero())
	Expect(db.Raw("SELECT count(*) FROM identity.password_tokens WHERE account_id = ?", accountID).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(BeZero())
	executor := build(effects)
	applied, err := executor.Execute(requesterCtx, approved.RequestID, approved.Version)
	Expect(err).NotTo(HaveOccurred())
	Expect(applied.Status).To(Equal(kind.Applied))
	_, err = executor.Execute(requesterCtx, approved.RequestID, approved.Version)
	Expect(err).NotTo(HaveOccurred())
	Expect(db.Raw("SELECT count(*) FROM identity.invitations WHERE account_id = ?", accountID).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(Equal(int64(1)))

	var mail entity.Invitation
	Expect(db.Where("account_id = ?", accountID).Take(&mail).Error).NotTo(HaveOccurred())
	block, err := aes.NewCipher(cfg.EncryptionKey)
	Expect(err).NotTo(HaveOccurred())
	aead, err := cipher.NewGCM(block)
	Expect(err).NotTo(HaveOccurred())
	plain, err := aead.Open(nil, mail.Nonce, mail.Ciphertext, []byte(accountID))
	Expect(err).NotTo(HaveOccurred())
	var content invitationservice.Content
	Expect(json.Unmarshal(plain, &content)).To(Succeed())
	link, err := url.Parse(content.URL)
	Expect(err).NotTo(HaveOccurred())
	query, err := url.ParseQuery(link.Fragment)
	Expect(err).NotTo(HaveOccurred())
	proof := query.Get("proof")
	exchangeOperation := exchangeimpl.New(accountimpl.New(db), tokens, coredatabase.NewUnitOfWork(db))
	// The verified execution supplies the tenant, not a configured cutover tenant.
	proofs := eligibilityimpl.NewProofGuard(accounts, tokens, locker, readiness, assignments, snapshots)
	disabledProofs := eligibilityimpl.NewProofGuard(accounts, tokens, locker, nil, assignments, snapshots)
	disabledAuth := exchangeimpl.NewGuarded(exchangeOperation, nil, disabledProofs)
	_, err = disabledAuth.Execute(ctx, proof, "invitation")
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	// Neither an unscoped caller nor a foreign verified tenant can exchange the proof.
	unscoped := context.Background()
	_, err = exchangeimpl.NewGuarded(exchangeOperation, nil, proofs).Execute(unscoped, proof, "invitation")
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	foreign := scopedSystem(ctx, "foreign-tenant")
	_, err = exchangeimpl.NewGuarded(exchangeOperation, nil, proofs).Execute(foreign, proof, "invitation")
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	// A live Registry lookup must agree with the verified project, even
	// when the proof is valid for a tenant of a different project.
	projectCtx := schoolgateway.WithTenantStateLookup(context.Background(), func(context.Context, string) (schoolgateway.TenantState, error) {
		return schoolgateway.TenantState{ProjectID: testProjectID, Active: true, Generation: 1}, nil
	})
	projectCtx, err = scope.WithVerifiedExecution(projectCtx, scope.Execution{
		Target:     scope.Target{Level: scope.Project, ProjectID: "22222222-2222-4222-8222-222222222222"},
		Capability: "identity.auth.invitation.exchange", CallerProjectID: "22222222-2222-4222-8222-222222222222",
		PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
	})
	Expect(err).NotTo(HaveOccurred())
	_, err = exchangeimpl.NewGuarded(exchangeOperation, nil, proofs).Execute(projectCtx, proof, "invitation")
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	enabledAuth := exchangeimpl.NewGuarded(exchangeOperation, nil, proofs)
	grant, err := enabledAuth.Execute(ctx, proof, "invitation")
	Expect(err).NotTo(HaveOccurred())
	hash, err := secrets.Digest(grant.Secret, 32)
	Expect(err).NotTo(HaveOccurred())
	token, err := tokens.Inspect(ctx, hash, authenticationconstants.SetupGrant, time.Now().UTC())
	Expect(err).NotTo(HaveOccurred())
	Expect(token.AccountVersion).NotTo(BeNil())
	Expect(*token.AccountVersion).To(Equal(before.Version + 1))

	// The exchanged proof is no longer deliverable, even if the worker never sent it.
	worker := invitationimpl.NewWorker(invitation.WorkerDependencies{
		Repository:  mailrepo.New(db),
		Accounts:    accounts,
		Tokens:      tokens,
		Locker:      locker,
		Assignments: assignments,
		Snapshots:   snapshots,
		Client:      nil,
		Config:      cfg,
		TenantState: lookup,
		Unit:        unit,
		Audit:       audit,
	})
	claimed, err := worker.RunOnce(ctx)
	Expect(err).NotTo(HaveOccurred())
	Expect(claimed).To(BeTrue())
	var suppressed entity.Invitation
	Expect(db.Where("id = ?", mail.ID).Take(&suppressed).Error).NotTo(HaveOccurred())
	Expect(suppressed.SuppressedAt).NotTo(BeNil())
	Expect(suppressed.SuppressionReason).NotTo(BeNil())
	Expect(*suppressed.SuppressionReason).To(Equal("INVALID_PROOF"))
	Expect(suppressed.SentAt).To(BeNil())

	setup := setupimpl.NewNormalized(accounts, accountimpl.NewSetupWriter(db), tokens, credentials, locker, readiness, assignments, snapshots, accountproducer.New(accountchangedimpl.New(eventStore, accountmapperimpl.New())))
	onboarding := accountservice.NewService(accountservice.Operations{
		Setup:       setupimpl.NewGuarded(setup, proofs),
		SetupStatus: setupstatusimpl.New(proofs),
	})
	status, err := onboarding.SetupStatus(ctx, grant.Secret)
	Expect(err).NotTo(HaveOccurred())
	Expect(status.Verified).To(BeTrue())
	// A stale setup grant cannot cross a Registry generation change.
	registryCtx := schoolgateway.WithTenantStateLookup(ctx, func(_ context.Context, id string) (schoolgateway.TenantState, error) {
		Expect(id).To(Equal(tenant))
		return schoolgateway.TenantState{ProjectID: testProjectID, Generation: 2, Active: true}, nil
	})
	_, err = onboarding.SetupStatus(registryCtx, grant.Secret)
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	_, err = onboarding.Setup(registryCtx, grant.Secret, accountdto.Setup{Password: "Test-setup-password-123"})
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	storedGrant, err := tokens.Inspect(ctx, hash, authenticationconstants.SetupGrant, time.Now().UTC())
	Expect(err).NotTo(HaveOccurred())
	Expect(storedGrant.Attempts).To(BeZero())
	disabled := accountservice.NewService(accountservice.Operations{
		Setup:       setupimpl.NewGuarded(setup, disabledProofs),
		SetupStatus: setupstatusimpl.New(disabledProofs),
	})
	_, err = disabled.SetupStatus(ctx, grant.Secret)
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	_, err = disabled.Setup(ctx, grant.Secret, accountdto.Setup{Password: "Test-setup-password-123"})
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	resend := resendimpl.NewNormalized(locker, readiness, authorizer, assignments, approvedInvitations, mailrepo.NewCooldownReader(db))
	Expect(resend.Execute(requesterCtx, accountID)).To(MatchError(authorization.ErrForbidden))
	var recent bool
	Expect(locker.Run(ctx, tenant, func(tx context.Context) error {
		var err error
		recent, err = mailrepo.NewCooldownReader(db).RecentSetup(tx, accountID, time.Now().UTC().Add(-30*time.Second))
		return err
	})).To(Succeed())
	Expect(recent).To(BeTrue())

	// Provision resend capability only in this disposable fixture.
	actor, err := principal.RequireTenant(requesterCtx)
	Expect(err).NotTo(HaveOccurred())
	_, err = newRegistryService(db).Register(ctx, registry.Request{Permissions: []authconstants.PermissionCode{authconstants.AccountResendInvitation}})
	Expect(err).NotTo(HaveOccurred())
	Expect(db.Exec("UPDATE identity.permissions SET active = true WHERE code = ?", authconstants.AccountResendInvitation).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.role_permissions(tenant_id, role_id, permission_id) SELECT ar.tenant_id, ar.role_id, p.permission_id FROM identity.account_roles ar CROSS JOIN identity.permissions p WHERE ar.tenant_id = ? AND ar.account_id = ? AND ar.assignment_type = 'PRIMARY' AND p.code = ? ON CONFLICT DO NOTHING", tenant, actor.AccountID, authconstants.AccountResendInvitation).Error).NotTo(HaveOccurred())
	Expect(resend.Execute(requesterCtx, accountID)).To(MatchError(accountrepo.ErrConflict))
	Expect(db.Exec("UPDATE identity.invitations SET created_at = ? WHERE id = ?", time.Now().UTC().Add(-time.Minute), mail.ID).Error).NotTo(HaveOccurred())

	// Concurrent authorized resends are serialized: exactly one rotates the proof.
	resends := make(chan error, 2)
	for range 2 {
		go func() { resends <- resend.Execute(requesterCtx, accountID) }()
	}
	successes := 0
	for range 2 {
		if err := <-resends; err == nil {
			successes++
		} else {
			Expect(err).To(MatchError(accountrepo.ErrConflict))
		}
	}
	Expect(successes).To(Equal(1))
	_, err = tokens.Inspect(ctx, hash, authenticationconstants.SetupGrant, time.Now().UTC())
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	var rotated entity.Invitation
	Expect(db.Where("account_id = ? AND id <> ?", accountID, mail.ID).Take(&rotated).Error).NotTo(HaveOccurred())
	rotatedProof := invitationProof(rotated, cfg.EncryptionKey)
	rotatedHash, err := secrets.Digest(rotatedProof, 32)
	Expect(err).NotTo(HaveOccurred())
	rotatedToken, err := tokens.Inspect(ctx, rotatedHash, authenticationconstants.AccountSetup, time.Now().UTC())
	Expect(err).NotTo(HaveOccurred())
	Expect(rotatedToken.AccountVersion).NotTo(BeNil())
	Expect(*rotatedToken.AccountVersion).To(Equal(before.Version + 1))

	// A second authorized resend invalidates a proof that was never exchanged.
	Expect(db.Exec("UPDATE identity.invitations SET created_at = ? WHERE id = ?", time.Now().UTC().Add(-time.Minute), rotated.ID).Error).NotTo(HaveOccurred())
	Expect(resend.Execute(requesterCtx, accountID)).To(Succeed())
	_, err = tokens.Inspect(ctx, rotatedHash, authenticationconstants.AccountSetup, time.Now().UTC())
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	var current entity.Invitation
	Expect(db.Where("account_id = ? AND id NOT IN ?", accountID, []string{mail.ID, rotated.ID}).Take(&current).Error).NotTo(HaveOccurred())
	currentProof := invitationProof(current, cfg.EncryptionKey)

	// Force deterministic claim order without sleeping or touching real transport.
	Expect(db.Exec("UPDATE identity.invitations SET next_attempt_at = ? WHERE id = ?", time.Now().UTC().Add(-time.Minute), rotated.ID).Error).NotTo(HaveOccurred())
	transport := &invitationTransport{}
	transport.fail.Store(true)
	worker = invitationimpl.NewWorker(invitation.WorkerDependencies{
		Repository:  mailrepo.New(db),
		Accounts:    accounts,
		Tokens:      tokens,
		Locker:      locker,
		Assignments: assignments,
		Snapshots:   snapshots,
		Client:      transport,
		Config:      cfg,
		TenantState: lookup,
		Unit:        unit,
		Audit:       audit,
	})
	claimed, err = worker.RunOnce(ctx)
	Expect(err).NotTo(HaveOccurred())
	Expect(claimed).To(BeTrue())
	Expect(transport.calls.Load()).To(BeZero())
	Expect(db.Where("id = ?", rotated.ID).Take(&rotated).Error).NotTo(HaveOccurred())
	Expect(rotated.SuppressedAt).NotTo(BeNil())
	Expect(rotated.SentAt).To(BeNil())

	claimed, err = worker.RunOnce(ctx)
	Expect(claimed).To(BeTrue())
	Expect(err).To(MatchError(errInvitationTransport))
	Expect(transport.calls.Load()).To(Equal(int32(1)))
	Expect(db.Where("id = ?", current.ID).Take(&current).Error).NotTo(HaveOccurred())
	Expect(current.SentAt).To(BeNil())
	Expect(current.LeaseUntil).To(BeNil())
	Expect(current.NextAttemptAt.After(time.Now().UTC())).To(BeTrue())
	Expect(db.Exec("UPDATE identity.invitations SET next_attempt_at = ? WHERE id = ?", time.Now().UTC().Add(-time.Second), current.ID).Error).NotTo(HaveOccurred())
	transport.fail.Store(false)

	// Two workers racing for the single due job may send it only once.
	type deliveryOutcome struct {
		claimed bool
		err     error
	}
	deliveries := make(chan deliveryOutcome, 2)
	for range 2 {
		go func() { claimed, err := worker.RunOnce(ctx); deliveries <- deliveryOutcome{claimed, err} }()
	}
	successes = 0
	for range 2 {
		result := <-deliveries
		Expect(result.err).NotTo(HaveOccurred())
		if result.claimed {
			successes++
		}
	}
	Expect(successes).To(Equal(1))
	Expect(transport.calls.Load()).To(Equal(int32(2)))
	Expect(db.Where("id = ?", current.ID).Take(&current).Error).NotTo(HaveOccurred())
	Expect(current.SentAt).NotTo(BeNil())
	Expect(current.SuppressedAt).To(BeNil())
	Expect(current.Attempts).To(Equal(2))
	verifyInvitationDeliveryAudit(db, tenant, accountID, mail.ID, rotated.ID, current.ID)
	grant, err = enabledAuth.Execute(ctx, currentProof, "invitation")
	Expect(err).NotTo(HaveOccurred())

	stale, err := secrets.NewSecret(32)
	Expect(err).NotTo(HaveOccurred())
	staleHash, err := secrets.Digest(stale, 32)
	Expect(err).NotTo(HaveOccurred())
	now := time.Now().UTC()
	Expect(tokens.Issue(ctx, entity.PasswordToken{TokenHash: staleHash, AccountID: accountID, AccountVersion: &before.Version, Purpose: authenticationconstants.SetupGrant, CreatedAt: now, ExpiresAt: now.Add(time.Minute)})).To(Succeed())
	_, err = setup.Execute(ctx, stale, accountdto.Setup{Password: "Test-setup-password-123"})
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))

	// Ineligible grants must block activation even after invitation approval.
	Expect(db.Exec("UPDATE identity.permissions SET active = false WHERE code = ?", authconstants.AccountRoleAssign).Error).NotTo(HaveOccurred())
	_, err = setup.Execute(ctx, grant.Secret, accountdto.Setup{Password: "Test-setup-password-123"})
	Expect(err).To(HaveOccurred())
	Expect(db.Exec("UPDATE identity.permissions SET active = true WHERE code = ?", authconstants.AccountRoleAssign).Error).NotTo(HaveOccurred())
	Expect(db.Raw("SELECT count(*) FROM identity.password_credentials WHERE account_id = ?", accountID).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(BeZero())
	activated, err := onboarding.Setup(ctx, grant.Secret, accountdto.Setup{Password: "Test-setup-password-123"})
	Expect(err).NotTo(HaveOccurred())
	Expect(activated.SetupCompleted).To(BeTrue())
	Expect(activated.Status).To(Equal(string(domainconstants.Active)))
	after, err := accounts.FindByID(ctx, accountID)
	Expect(err).NotTo(HaveOccurred())
	Expect(after.Version).To(Equal(before.Version + 2))
	Expect(after.PrimaryRoleID).NotTo(BeNil())
	Expect(*after.PrimaryRoleID).To(Equal(roleID))
	verified, err := credentials.Verify(ctx, accountID, "Test-setup-password-123")
	Expect(err).NotTo(HaveOccurred())
	Expect(verified).To(BeTrue())
	_, err = setup.Execute(ctx, grant.Secret, accountdto.Setup{Password: "Test-setup-password-123"})
	Expect(err).To(MatchError(tokenrepo.ErrInvalidToken))
	verifyRecoveryGuard(ctx, db, tenant, accountID)
}

var errInvitationTransport = errors.New("injected invitation transport failure")

type invitationTransport struct {
	integrationclient.Client
	calls atomic.Int32
	fail  atomic.Bool
}

func (transport *invitationTransport) SendSystemMail(context.Context, string, integrationclient.SystemMailRequest) (integrationclient.SystemMailReceipt, error) {
	transport.calls.Add(1)
	if transport.fail.Load() {
		return integrationclient.SystemMailReceipt{}, errInvitationTransport
	}
	return integrationclient.SystemMailReceipt{}, nil
}

func invitationProof(mail entity.Invitation, key []byte) string {
	block, err := aes.NewCipher(key)
	Expect(err).NotTo(HaveOccurred())
	aead, err := cipher.NewGCM(block)
	Expect(err).NotTo(HaveOccurred())
	plain, err := aead.Open(nil, mail.Nonce, mail.Ciphertext, []byte(mail.AccountID))
	Expect(err).NotTo(HaveOccurred())
	var content invitationservice.Content
	Expect(json.Unmarshal(plain, &content)).To(Succeed())
	link, err := url.Parse(content.URL)
	Expect(err).NotTo(HaveOccurred())
	query, err := url.ParseQuery(link.Fragment)
	Expect(err).NotTo(HaveOccurred())
	return query.Get("proof")
}

func verifyInvitationDeliveryAudit(db *gorm.DB, tenant string, accountID string, originalID string, rotatedID string, currentID string) {
	type auditRow struct {
		EventType     string
		Attempt       int
		Reason        *string
		NextAttemptAt *time.Time
	}
	read := func(id string) []auditRow {
		var rows []auditRow
		Expect(db.Raw("SELECT p#>>'{data,operation}' AS event_type, (p#>>'{data,data,attempt}')::int AS attempt, p#>>'{data,data,reason}' AS reason, (p#>>'{data,data,nextAttemptAt}')::timestamptz AS next_attempt_at FROM (SELECT event_id, convert_from(payload,'UTF8')::jsonb AS p FROM infrastructure.messaging) events WHERE p->>'eventType' = 'audit.activity.occurred.v1' AND p#>>'{data,source}' = 'identity' AND p#>>'{data,tenantId}' = ? AND p#>>'{data,subjectAccountId}' = ? AND p#>>'{data,assetType}' = 'INVITATION' AND p#>>'{data,assetId}' = ? ORDER BY (p->>'occurredAt')::timestamptz, event_id", tenant, accountID, id).Scan(&rows).Error).NotTo(HaveOccurred())
		return rows
	}
	invalid := "INVALID_PROOF"
	for _, id := range []string{originalID, rotatedID} {
		Expect(read(id)).To(Equal([]auditRow{
			{EventType: "QUEUED", Attempt: 0},
			{EventType: "CLAIMED", Attempt: 1},
			{EventType: "SUPPRESSED", Attempt: 1, Reason: &invalid},
		}))
	}
	rows := read(currentID)
	Expect(rows).To(HaveLen(5))
	Expect(rows[0]).To(Equal(auditRow{EventType: "QUEUED", Attempt: 0}))
	Expect(rows[1]).To(Equal(auditRow{EventType: "CLAIMED", Attempt: 1}))
	Expect(rows[2].EventType).To(Equal("RETRY_SCHEDULED"))
	Expect(rows[2].Attempt).To(Equal(1))
	Expect(rows[2].Reason).NotTo(BeNil())
	Expect(*rows[2].Reason).To(Equal("DELIVERY_FAILED"))
	Expect(rows[2].NextAttemptAt).NotTo(BeNil())
	Expect(rows[3]).To(Equal(auditRow{EventType: "CLAIMED", Attempt: 2}))
	Expect(rows[4]).To(Equal(auditRow{EventType: "DELIVERED", Attempt: 2}))
	var count int64
	Expect(db.Raw("SELECT count(*) FROM (SELECT event_id, (p#>>'{data,tenantId}') AS tenant_id, (p#>>'{data,accountId}')::uuid AS account_id, (p->>'aggregateId')::uuid AS invitation_id, p#>>'{data,operation}' AS event_type, (p#>>'{data,attempt}')::int AS attempt, p#>>'{data,reason}' AS reason, (p#>>'{data,nextAttemptAt}')::timestamptz AS next_attempt_at, (p->>'occurredAt')::timestamptz AS occurred_at FROM (SELECT event_id,convert_from(payload,'UTF8')::jsonb AS p FROM infrastructure.messaging) m WHERE p->>'eventType' = 'identity.invitation.delivery.changed.v1') a WHERE account_id = ? AND tenant_id IS DISTINCT FROM ?", accountID, tenant).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(BeZero())
	Expect(read(currentID)).To(Equal(rows))
}
