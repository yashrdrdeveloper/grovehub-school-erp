package rbac_test

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	identityevents "grovehub/services/identity/internal/resources/tests/helpers/identityevents"
	"net/http"
	"net/http/httptest"
	"strings"

	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	schoolgateway "grovehub/libs/platform/session"
	authimpl "grovehub/services/identity/internal/app/bootstrap/impl/services/authorization"
	capabilityimpl "grovehub/services/identity/internal/app/bootstrap/impl/services/capability"
	rolebootstrap "grovehub/services/identity/internal/app/bootstrap/impl/services/role"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	controller "grovehub/services/identity/internal/app/controller/role/restricted/impl"
	dto "grovehub/services/identity/internal/app/dto/role"
	producer "grovehub/services/identity/internal/app/events/producers/rolemetadata/impl"
	rolemetadataoperation "grovehub/services/identity/internal/app/events/producers/rolemetadata/operations/changed/impl"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	permissionimpl "grovehub/services/identity/internal/app/repository/permission/impl"
	repo "grovehub/services/identity/internal/app/repository/role"
	roleimpl "grovehub/services/identity/internal/app/repository/role/impl"
	rolepersonaimpl "grovehub/services/identity/internal/app/repository/rolepersona/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	capabilityrepo "grovehub/services/identity/internal/app/services/capability/readmodel/impl"
	"grovehub/services/identity/internal/app/services/registry"
	messaging "grovehub/services/infrastructure/client/messaging"
)

func verifyRoleMetadata(ctx context.Context, db *gorm.DB, tenant string, requester string, reviewer string, managementRole string, store messaging.EventStore) {
	codes := []authconstants.PermissionCode{authconstants.RoleCreate, authconstants.RoleUpdate}
	_, err := newRegistryService(db).Register(ctx, registry.Request{Permissions: codes})
	Expect(err).NotTo(HaveOccurred())
	Expect(db.Exec("UPDATE identity.permissions SET active = true WHERE code IN ?", codes).Error).NotTo(HaveOccurred())
	Expect(db.Exec("INSERT INTO identity.role_permissions(tenant_id, role_id, permission_id) SELECT ?, ?, permission_id FROM identity.permissions WHERE code IN ? ON CONFLICT DO NOTHING", tenant, managementRole, codes).Error).NotTo(HaveOccurred())
	requesterCtx := scopedPrincipal(ctx, schoolgateway.Principal{TenantID: tenant, AccountID: requester, SessionID: "requester-session"})
	reviewerCtx := scopedPrincipal(ctx, schoolgateway.Principal{TenantID: tenant, AccountID: reviewer, SessionID: "reviewer-session"})
	authorizer := authimpl.New(newAuthorizationReadModel(db))
	locker := newAuthorityLocker(db)
	roles := roleimpl.New(db)
	service := rolebootstrap.New(rolebootstrap.Dependencies{
		Repository:  roles,
		Personas:    rolepersonaimpl.New(db),
		Authorizer:  authorizer,
		Locker:      locker,
		States:      roleimpl.NewStateLocker(db),
		Assignments: accountroleimpl.NewRoleAssignmentCounter(db),
		Recorder:    producer.New(rolemetadataoperation.New(identityevents.New(store))),
	})
	failing := rolebootstrap.New(rolebootstrap.Dependencies{
		Repository:  roles,
		Personas:    rolepersonaimpl.New(db),
		Authorizer:  authorizer,
		Locker:      locker,
		States:      roleimpl.NewStateLocker(db),
		Assignments: accountroleimpl.NewRoleAssignmentCounter(db),
		Recorder:    producer.New(rolemetadataoperation.New(identityevents.New(failingOutbox{}))),
	})
	draft := dto.CreateDraft{Name: "Audited role draft", Description: "Initial metadata", Personas: []authconstants.PersonaCode{"TEACHER"}}
	_, err = service.CreateDraft(reviewerCtx, draft)
	Expect(err).To(MatchError(authorization.ErrForbidden))
	_, err = failing.CreateDraft(requesterCtx, draft)
	Expect(err).To(MatchError(errInjectedOutbox))
	var count int64
	Expect(db.Raw("SELECT count(*) FROM identity.roles WHERE tenant_id = ? AND normalized_name = 'audited role draft'", tenant).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(BeZero())
	Expect(db.Raw("SELECT count(*) FROM (SELECT event_id::uuid AS event_id, p#>>'{data,tenantId}' AS tenant_id, (p->>'aggregateId')::uuid AS role_id, p#>>'{data,operation}' AS operation, p AS event_payload FROM (SELECT event_id, convert_from(payload,'UTF8')::jsonb AS p FROM infrastructure.messaging) x WHERE p->>'eventType' = 'identity.role.metadata.changed.v1') a WHERE tenant_id = ?", tenant).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(BeZero())

	created, err := service.CreateDraft(requesterCtx, draft)
	Expect(err).NotTo(HaveOccurred())
	Expect(created.Version).To(Equal(int64(1)))
	Expect(created.Status).To(Equal(string(domainconstants.RoleInactive)))
	draft.Name = " AUDITED ROLE DRAFT "
	_, err = service.CreateDraft(requesterCtx, draft)
	Expect(err).To(MatchError(repo.ErrConflict))
	update := dto.UpdateMetadata{Name: "Audited draft renamed", Description: "Updated metadata", Personas: []authconstants.PersonaCode{"COORDINATOR"}, Version: 1}
	_, err = service.UpdateMetadata(requesterCtx, managementRole, update)
	Expect(err).To(MatchError(repo.ErrLiveRole))
	_, err = failing.UpdateMetadata(requesterCtx, created.RoleID, update)
	Expect(err).To(MatchError(errInjectedOutbox))
	preserved, err := roles.FindByID(ctx, tenant, created.RoleID)
	Expect(err).NotTo(HaveOccurred())
	Expect(preserved.Role.Name).To(Equal(created.Name))
	Expect(preserved.Role.Version).To(Equal(int64(1)))
	Expect(preserved.Personas).To(Equal([]authconstants.PersonaCode{"TEACHER"}))

	api := controller.New(service)
	request := httptest.NewRequest(http.MethodPatch, "/identity/protected/roles/"+created.RoleID, strings.NewReader(`{"name":"Audited draft renamed","description":"Updated metadata","personas":["COORDINATOR"],"version":1}`)).WithContext(requesterCtx)
	request.SetPathValue("roleId", created.RoleID)
	response := httptest.NewRecorder()
	api.UpdateMetadata(response, request)
	Expect(response.Code).To(Equal(http.StatusOK))
	updated, err := roles.FindByID(ctx, tenant, created.RoleID)
	Expect(err).NotTo(HaveOccurred())
	Expect(updated.Role.Version).To(Equal(int64(2)))
	Expect(updated.Role.Name).To(Equal(update.Name))
	Expect(updated.Personas).To(Equal(update.Personas))
	_, err = service.UpdateMetadata(requesterCtx, created.RoleID, update)
	Expect(err).To(MatchError(repo.ErrVersionConflict))
	grants, err := roles.Permissions(ctx, tenant, created.RoleID)
	Expect(err).NotTo(HaveOccurred())
	Expect(grants.Codes).To(BeEmpty())

	Expect(db.Raw("SELECT count(*) FROM (SELECT convert_from(payload,'UTF8')::jsonb AS p FROM infrastructure.messaging) events WHERE p->>'eventType' = 'audit.activity.occurred.v1' AND p#>>'{data,source}' = 'identity' AND p#>>'{data,tenantId}' = ? AND p#>>'{data,assetType}' = 'ROLE' AND p#>>'{data,assetId}' = ?", tenant, created.RoleID).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(Equal(int64(2)))
	Expect(db.Raw("SELECT count(*) FROM (SELECT convert_from(payload,'UTF8')::jsonb AS p FROM infrastructure.messaging) events WHERE p->>'eventType' = 'audit.activity.occurred.v1' AND p#>>'{data,source}' = 'identity' AND p#>>'{data,tenantId}' = ? AND p#>>'{data,assetType}' = 'ROLE' AND p#>>'{data,assetId}' = ? AND p#>>'{data,operation}' = 'UPDATED' AND p#>>'{data,data,old,role,name}' = ? AND p#>>'{data,data,new,role,name}' = ?", tenant, created.RoleID, created.Name, update.Name).Scan(&count).Error).NotTo(HaveOccurred())
	Expect(count).To(Equal(int64(1)))
	response = httptest.NewRecorder()
	api.CreateDraft(response, httptest.NewRequest(http.MethodPost, "/identity/protected/roles", strings.NewReader(`{"name":"No bypass","personas":["TEACHER"],"status":"ACTIVE"}`)).WithContext(requesterCtx))
	Expect(response.Code).To(Equal(http.StatusBadRequest))
	response = httptest.NewRecorder()
	api.CreateDraft(response, httptest.NewRequest(http.MethodPost, "/identity/protected/roles", strings.NewReader(`{"name":"Another draft","personas":["TEACHER"]}`)).WithContext(requesterCtx))
	Expect(response.Code).To(Equal(http.StatusCreated))
	discovery, err := capabilityimpl.New(capabilityrepo.New(permissionimpl.NewTenantCatalogLister(db)), locker, authorizer, nil).Discover(requesterCtx)
	Expect(err).NotTo(HaveOccurred())
	Expect(discovery.Actions["roleCreate"]).To(BeTrue())
	Expect(discovery.Actions["roleUpdate"]).To(BeTrue())
	Expect(discovery.Actions["accountCreate"]).To(BeFalse())
}
