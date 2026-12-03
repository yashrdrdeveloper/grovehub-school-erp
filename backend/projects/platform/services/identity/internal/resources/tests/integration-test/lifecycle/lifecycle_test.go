// Cross-project lifecycle test. School and Internal Tool run as separate
// executables; Platform uses its real HTTP gateway, controllers and databases.
package lifecycle_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gateway "grovehub/launcher"
	coredatabase "grovehub/libs/core/database"
	core "grovehub/libs/core/gateway"
	schoolgateway "grovehub/libs/platform/session"
	"grovehub/services/audit"
	"grovehub/services/identity"
	"grovehub/services/identity/internal/app/config"
	protected "grovehub/services/identity/internal/app/controller/authentication/protected/impl"
	public "grovehub/services/identity/internal/app/controller/authentication/public/impl"
	sessioncontroller "grovehub/services/identity/internal/app/controller/session/restricted/impl"
	"grovehub/services/identity/internal/app/entity"
	mapper "grovehub/services/identity/internal/app/mappers/account/impl"
	accounts "grovehub/services/identity/internal/app/repository/account/impl"
	authority "grovehub/services/identity/internal/app/repository/authority/impl"
	credentialrepo "grovehub/services/identity/internal/app/repository/credential/impl"
	mailrepo "grovehub/services/identity/internal/app/repository/invitation/impl"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken/impl"
	sessions "grovehub/services/identity/internal/app/repository/session/impl"
	identityroutes "grovehub/services/identity/internal/app/routes"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	authimpl "grovehub/services/identity/internal/app/services/authentication/impl"
	changepasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/changepassword/impl"
	exchangeimpl "grovehub/services/identity/internal/app/services/authentication/operations/exchange/impl"
	forgotimpl "grovehub/services/identity/internal/app/services/authentication/operations/forgot/impl"
	inspectimpl "grovehub/services/identity/internal/app/services/authentication/operations/inspectproof/impl"
	logoutimpl "grovehub/services/identity/internal/app/services/authentication/operations/logout/impl"
	logoutallimpl "grovehub/services/identity/internal/app/services/authentication/operations/logoutall/impl"
	meimpl "grovehub/services/identity/internal/app/services/authentication/operations/me/impl"
	reauthenticateimpl "grovehub/services/identity/internal/app/services/authentication/operations/reauthenticate/impl"
	reconcile "grovehub/services/identity/internal/app/services/authentication/operations/reconciletenant"
	refreshimpl "grovehub/services/identity/internal/app/services/authentication/operations/refresh/impl"
	resetpasswordimpl "grovehub/services/identity/internal/app/services/authentication/operations/resetpassword/impl"
	revokesessionimpl "grovehub/services/identity/internal/app/services/authentication/operations/revokesession/impl"
	sessionsimpl "grovehub/services/identity/internal/app/services/authentication/operations/sessions/impl"
	normal "grovehub/services/identity/internal/app/services/authentication/strategies/normal"
	loginimpl "grovehub/services/identity/internal/app/services/authentication/strategies/normal/operations/login/impl"
	credentials "grovehub/services/identity/internal/app/services/credential/impl"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
	security "grovehub/services/identity/internal/app/services/security"
	access "grovehub/services/identity/internal/app/services/security/impl"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	cookieimpl "grovehub/services/identity/internal/app/transport/cookies/impl"
	"grovehub/services/infrastructure"
	"grovehub/services/infrastructure/client/messaging"
	"grovehub/services/integration"
	"grovehub/services/registry"
)

type idleBroker struct{ messaging.MessagingClient }

func (idleBroker) Consume(ctx context.Context, _ string, _ messaging.MessageHandler) error {
	<-ctx.Done()
	return ctx.Err()
}
func (idleBroker) Health(context.Context) error { return nil }

type identityBoundary struct {
	security.AccessVerifier
	policy *routepolicy.Policy
}

func (b identityBoundary) AuthorizeProtectedRoute(ctx context.Context, pattern string) error {
	return b.policy.Authorize(ctx, pattern)
}

type key struct {
	config  core.WorkloadKeyConfig
	private ed25519.PrivateKey
}

func newKey(t *testing.T, id, issuer, subject string, scopes ...string) key {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key{core.WorkloadKeyConfig{KeyID: id, PublicKey: base64.RawURLEncoding.EncodeToString(pub), Issuer: issuer, Subject: subject, Scopes: scopes}, priv}
}
func (k key) secret() string { return base64.RawURLEncoding.EncodeToString(k.private) }
func jsonText(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func waitFor(t *testing.T, ctx context.Context, d time.Duration, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
	t.Fatal("condition did not become true")
}
func runChild(t *testing.T, ctx context.Context, path string, env []string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fixture command failed: %v\n%s", err, out)
	}
}

func TestCrossProjectSchoolLifecycle(t *testing.T) {
	schoolBin, toolBin, dsn := os.Getenv("LIFECYCLE_SCHOOL_BIN"), os.Getenv("LIFECYCLE_INTERNAL_TEST_BIN"), os.Getenv("LIFECYCLE_PLATFORM_DSN")
	if schoolBin == "" && toolBin == "" && dsn == "" {
		t.Skip("requires independent disposable project fixtures")
	}
	if schoolBin == "" || toolBin == "" || dsn == "" {
		t.Fatal("incomplete lifecycle fixture configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	must(t, err)
	sqlDB, err := db.DB()
	must(t, err)
	defer sqlDB.Close()
	var name string
	must(t, db.Raw("SELECT current_database()").Scan(&name).Error)
	if name != "groovehub_lifecycle_test" {
		t.Fatal("disposable Platform database required")
	}
	var existing int64
	must(t, db.Raw("SELECT count(*) FROM information_schema.schemata WHERE schema_name IN ('identity','integration','audit','registry')").Scan(&existing).Error)
	if existing != 0 {
		t.Fatal("Platform lifecycle database must be fresh")
	}
	must(t, identity.Bootstrap().Migration().Run(ctx, db))
	must(t, infrastructure.Bootstrap().Migration().Run(ctx, db))
	must(t, integration.Bootstrap().Migration().Run(ctx, db))
	must(t, audit.Bootstrap().Migration().Run(ctx, db))
	must(t, registry.Bootstrap().Migration().Run(ctx, db))

	school, other, readerID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	projectID := uuid.NewString()
	accountID, otherAccount := uuid.NewString(), uuid.NewString()
	personID, err := uuid.NewV7()
	must(t, err)
	otherPersonID, err := uuid.NewV7()
	must(t, err)
	statusKey := newKey(t, "lifecycle-status", "internal-tool-school-status", "internal-tool-school-status:"+school, "internal.school.registry.status")
	directoryKey := newKey(t, "lifecycle-directory", "internal-tool-school-directory", "internal-tool-school-directory:"+readerID, "internal.school.registry.read")
	tenantKey := newKey(t, "lifecycle-tenant-status", "fixture-operator", "fixture-operator", "registry.tenant.status")
	registrationKey := newKey(t, "lifecycle-registration", "fixture-registration", "fixture-registration", "registry.tenant.read")
	pendingTenant := uuid.NewString()
	receiptKey := newKey(t, "lifecycle-receipt", "school-registry-status-audit", "school-registry-status-audit:"+school, "audit.receipt.write")
	readerKey := newKey(t, "lifecycle-reader", "internal-tool-school-receipt-reader", "internal-tool-school-receipt-reader", "audit.receipt.read")
	// Seed explicit Registry ownership and exact workload grants in the disposable fixture.
	must(t, db.Exec("INSERT INTO registry.projects(project_id,code,name,status) VALUES(?, 'school-test', 'School test', 'ACTIVE')", projectID).Error)
	for _, tenantID := range []string{school, other} {
		must(t, db.Exec("INSERT INTO registry.tenants(tenant_id,project_id,external_reference,status) VALUES(?,?,?,'ACTIVE')", tenantID, projectID, "school-"+tenantID).Error)
	}
	must(t, db.Exec("INSERT INTO registry.tenants(tenant_id,project_id,external_reference,status) VALUES(?,?,?,'DISABLED')", pendingTenant, projectID, "school-"+pendingTenant).Error)
	for _, credential := range []key{receiptKey, readerKey, tenantKey, registrationKey} {
		workloadID := uuid.NewString()
		must(t, db.Exec("INSERT INTO registry.workloads(workload_id,issuer,subject,status,updated_at) VALUES(?,?,?,'ACTIVE',now()-interval '1 minute')", workloadID, credential.config.Issuer, credential.config.Subject).Error)
		publicKey, err := base64.RawURLEncoding.DecodeString(credential.config.PublicKey)
		must(t, err)
		must(t, db.Exec("INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until) VALUES(?,?,?,now()-interval '1 minute',now()+interval '1 hour')", credential.config.KeyID, workloadID, publicKey).Error)
		targets := []string{school}
		if credential.config.KeyID == registrationKey.config.KeyID {
			targets = append(targets, other, pendingTenant)
		}
		for _, target := range targets {
			must(t, db.Exec("INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,created_at) VALUES(?,?,?,?,'TENANT',?,now()-interval '1 minute')", uuid.NewString(), workloadID, projectID, target, credential.config.Scopes[0]).Error)
		}
		if credential.config.KeyID == tenantKey.config.KeyID {
			must(t, db.Exec("INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,created_at) VALUES(?,?,?,?,'TENANT','registry.tenant.read',now()-interval '1 minute')", uuid.NewString(), workloadID, projectID, school).Error)
		}
	}
	registryRuntime, err := registry.Bootstrap().Build(registry.Dependencies{DB: db, Audience: "platform"})
	must(t, err)
	auditKey := newKey(t, "lifecycle-audit", "fixture-audit", "fixture-audit")
	auditWorkload := uuid.NewString()
	must(t, db.Exec("INSERT INTO registry.workloads(workload_id,project_id,issuer,subject,status,updated_at) VALUES(?,?,?,?,'ACTIVE',now()-interval '1 minute')", auditWorkload, projectID, auditKey.config.Issuer, auditKey.config.Subject).Error)
	auditPublic, err := base64.RawURLEncoding.DecodeString(auditKey.config.PublicKey)
	must(t, err)
	must(t, db.Exec("INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until) VALUES(?,?,?,now()-interval '1 minute',now()+interval '1 hour')", auditKey.config.KeyID, auditWorkload, auditPublic).Error)
	for _, tenant := range []string{school, other} {
		must(t, db.Exec("INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,allow_delegation,created_at) VALUES(?,?,?,?,'TENANT','audit.search',true,now()-interval '1 minute')", uuid.NewString(), auditWorkload, projectID, tenant).Error)
	}
	identityKey := newKey(t, "lifecycle-identity", "fixture-identity", "fixture-identity")
	identityWorkload := uuid.NewString()
	must(t, db.Exec("INSERT INTO registry.workloads(workload_id,project_id,issuer,subject,status,updated_at) VALUES(?,?,?,?,'ACTIVE',now()-interval '1 minute')", identityWorkload, projectID, identityKey.config.Issuer, identityKey.config.Subject).Error)
	identityPublic, err := base64.RawURLEncoding.DecodeString(identityKey.config.PublicKey)
	must(t, err)
	must(t, db.Exec("INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until) VALUES(?,?,?,now()-interval '1 minute',now()+interval '1 hour')", identityKey.config.KeyID, identityWorkload, identityPublic).Error)
	for _, capability := range []string{"identity.auth.login", "identity.auth.refresh", "identity.auth.forgot", "identity.auth.recovery.validate", "identity.auth.recovery.exchange", "identity.auth.reset.status", "identity.auth.reset", "identity.auth.session.resolve"} {
		must(t, db.Exec("INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,scope,capability,created_at) VALUES(?,?,?,'PROJECT',?,now()-interval '1 minute')", uuid.NewString(), identityWorkload, projectID, capability).Error)
	}
	for _, tenant := range []string{school, other} {
		for _, capability := range []string{"identity.auth.me", "identity.auth.logout"} {
			must(t, db.Exec("INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,allow_delegation,created_at) VALUES(?,?,?,?,'TENANT',?,true,now()-interval '1 minute')", uuid.NewString(), identityWorkload, projectID, tenant, capability).Error)
		}
	}
	integrationKey := newKey(t, "lifecycle-integration", "fixture-integration", "fixture-integration")
	integrationWorkload := uuid.NewString()
	must(t, db.Exec("INSERT INTO registry.workloads(workload_id,project_id,issuer,subject,status,updated_at) VALUES(?,?,?,?,'ACTIVE',now()-interval '1 minute')", integrationWorkload, projectID, integrationKey.config.Issuer, integrationKey.config.Subject).Error)
	integrationPublic, err := base64.RawURLEncoding.DecodeString(integrationKey.config.PublicKey)
	must(t, err)
	must(t, db.Exec("INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until) VALUES(?,?,?,now()-interval '1 minute',now()+interval '1 hour')", integrationKey.config.KeyID, integrationWorkload, integrationPublic).Error)
	for _, tenant := range []string{school, other} {
		must(t, db.Exec("INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,allow_delegation,created_at) VALUES(?,?,?,?,'TENANT','integration.list',true,now()-interval '1 minute')", uuid.NewString(), integrationWorkload, projectID, tenant).Error)
	}
	// School's real command owns registry migrations and the HTTP listener.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	address := listener.Addr().String()
	must(t, listener.Close())
	schoolOrigin := "http://" + address
	lookup, err := schoolgateway.BindProjectTenantState(projectID, func(ctx context.Context, project, tenant string) (schoolgateway.TenantState, error) {
		state, err := registryRuntime.Authorization().TenantState(ctx, project, tenant)
		return schoolgateway.TenantState{ProjectID: project, Generation: state.SessionGeneration, Active: state.Active}, err
	})
	must(t, err)
	check := schoolgateway.ActiveTenantCheck(lookup)

	ar, sr, tr := accounts.New(db), sessions.New(db), tokens.New(db)
	cred := credentials.New(credentialrepo.New(db))
	const password = "Lifecycle-test-password-123"
	for _, row := range []struct{ id, tenant, person string }{{accountID, school, personID.String()}, {otherAccount, other, otherPersonID.String()}} {
		must(t, db.Exec("INSERT INTO identity.accounts(account_id,person_gid,tenant_id,email,status) VALUES (?,?,?,?,'ACTIVE')", row.id, row.person, row.tenant, row.id+"@example.test").Error)
		must(t, cred.Set(ctx, row.id, password))
	}
	eventStore := infrastructure.NewEventStore(db)
	producer := audit.NewProducer(eventStore)
	sender := invitation.New(tr, mailrepo.New(db, producer), config.Config{EncryptionKey: make([]byte, 32), ResetURL: "https://school.example/reset-password"})
	unit := coredatabase.NewUnitOfWork(db)
	base := authimpl.New(authimpl.Operations{
		InspectProof:   inspectimpl.New(ar, tr),
		Login:          normal.New(loginimpl.New(ar, sr, cred)),
		Refresh:        refreshimpl.New(ar, sr),
		Forgot:         forgotimpl.New(ar, sender, unit),
		Exchange:       exchangeimpl.New(ar, tr, unit),
		ResetPassword:  resetpasswordimpl.New(ar, sr, tr, cred, unit),
		Reauthenticate: reauthenticateimpl.New(sr, cred),
		ChangePassword: changepasswordimpl.New(sr, cred, unit),
		Logout:         logoutimpl.New(sr),
		LogoutAll:      logoutallimpl.New(sr),
		Sessions:       sessionsimpl.New(sr),
		RevokeSession:  revokesessionimpl.New(sr),
		Me:             meimpl.New(ar, mapper.New()),
	})
	auth := authimpl.NewRecoveryGuard(base, ar, tr, sr, authority.New(db), sender, producer)
	actor := identityBoundary{AccessVerifier: access.New(ar, sr, nil), policy: routepolicy.NewWithExecution(nil, nil, check)}
	t.Setenv("GROVEHUB_INTEGRATION_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	// No real provider or message broker is required for mailbox listing or
	// the synchronous receipt ledger. Consumer loops stop on cancellation.
	for _, v := range []string{"GROVEHUB_GMAIL_CLIENT_ID", "GROVEHUB_OUTLOOK_CLIENT_ID", "GROVEHUB_GMAIL_PUBSUB_TOPIC", "GROVEHUB_GMAIL_PUBSUB_AUDIENCE", "GROVEHUB_GMAIL_PUBSUB_SERVICE_ACCOUNT"} {
		t.Setenv(v, "")
	}
	integrationModule, err := integration.Bootstrap().Build(integration.Dependencies{DB: db, Events: idleBroker{}, Audit: producer, TenantState: []schoolgateway.TenantStateLookup{lookup}})
	must(t, err)
	defer integrationModule.Close()
	auditModule, err := audit.Bootstrap().Build(audit.Dependencies{DB: db, Events: idleBroker{}, Access: actor})
	must(t, err)
	defer auditModule.Close()
	mux := http.NewServeMux()
	pub := public.New(auth, cookieimpl.New())
	prot := protected.New(auth, cookieimpl.New())
	mux.HandleFunc("POST /identity/restricted/auth/login", pub.Login)
	mux.HandleFunc("POST /identity/restricted/auth/refresh", pub.Refresh)
	mux.HandleFunc("POST /identity/restricted/auth/forgot-password", pub.ForgotPassword)
	mux.HandleFunc("GET /identity/restricted/auth/recovery/validate", pub.RecoveryValidate)
	mux.HandleFunc("POST /identity/restricted/auth/recovery/exchange", pub.RecoveryExchange)
	mux.HandleFunc("GET /identity/restricted/auth/reset-password/status", pub.ResetGrantStatus)
	mux.HandleFunc("POST /identity/restricted/auth/reset-password", pub.ResetPassword)
	mux.HandleFunc("GET /identity/restricted/auth/me", prot.Me)
	mux.HandleFunc("POST /identity/restricted/auth/logout", prot.Logout)
	identityroutes.RegisterSessionResolution(mux, sessioncontroller.New(actor))
	integrationModule.RegisterHTTP(mux)
	auditModule.RegisterHTTP(mux)
	scopedMux := http.NewServeMux()
	registryRuntime.RegisterHTTP(scopedMux)
	must(t, audit.RegisterScopedHTTP(scopedMux, db, registryRuntime.Authorization()))
	receiptPath := "/audit/restricted/projects/" + projectID + "/tenants/" + school + "/mutation-receipts"
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	workloads := gateway.NewRegistryWorkloadVerifier(registryRuntime.Authorization(), actor, integrationModule)
	const browserOrigin = "http://127.0.0.1:4173"
	runtime := gateway.NewExternalGateway(mux, actor, workloads, browserOrigin)
	restricted := core.RestrictedOnly(mux, runtime)
	var receiptAttempts atomic.Int32
	var lostAcknowledgment atomic.Bool
	platform := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Match production launcher composition: install live Registry ownership.
		r = r.WithContext(schoolgateway.WithTenantStateLookup(r.Context(), lookup))
		if strings.HasPrefix(r.URL.Path, "/registry/restricted/") {
			scopedMux.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/ready" {
			runtime.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == receiptPath {
			receiptAttempts.Add(1)
			// Simulate an acknowledgment lost after the first committed receipt.
			if lostAcknowledgment.CompareAndSwap(false, true) {
				rec := httptest.NewRecorder()
				scopedMux.ServeHTTP(rec, r)
				if rec.Code == 204 {
					w.WriteHeader(503)
					return
				}
				w.WriteHeader(rec.Code)
				return
			}
			scopedMux.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == receiptPath+"/search" {
			scopedMux.ServeHTTP(w, r)
			return
		}
		restricted.ServeHTTP(w, r)
	}))
	defer platform.Close()
	schoolEnv := []string{
		"SCHOOL_DATABASE_URL=" + os.Getenv("PROJECT_SCHOOL_TEST_DSN"),
		"GROOVEHUB_HTTP_ADDR=" + address,
		"PLATFORM_ORIGIN=" + platform.URL,
		"SCHOOL_ALLOWED_ORIGIN=" + browserOrigin,
		"SCHOOL_AUDIT_WORKLOAD_AUDIENCE=platform",
		"SCHOOL_AUDIT_WORKLOAD_ISSUER=" + auditKey.config.Issuer,
		"SCHOOL_AUDIT_WORKLOAD_SUBJECT=" + auditKey.config.Subject,
		"SCHOOL_AUDIT_WORKLOAD_KEY_ID=" + auditKey.config.KeyID,
		"SCHOOL_AUDIT_WORKLOAD_PRIVATE_KEY=" + auditKey.secret(),
		"SCHOOL_IDENTITY_WORKLOAD_AUDIENCE=platform",
		"SCHOOL_IDENTITY_WORKLOAD_ISSUER=" + identityKey.config.Issuer,
		"SCHOOL_IDENTITY_WORKLOAD_SUBJECT=" + identityKey.config.Subject,
		"SCHOOL_IDENTITY_WORKLOAD_KEY_ID=" + identityKey.config.KeyID,
		"SCHOOL_IDENTITY_WORKLOAD_PRIVATE_KEY=" + identityKey.secret(),
		"SCHOOL_INTEGRATION_WORKLOAD_AUDIENCE=platform",
		"SCHOOL_INTEGRATION_WORKLOAD_ISSUER=" + integrationKey.config.Issuer,
		"SCHOOL_INTEGRATION_WORKLOAD_SUBJECT=" + integrationKey.config.Subject,
		"SCHOOL_INTEGRATION_WORKLOAD_KEY_ID=" + integrationKey.config.KeyID,
		"SCHOOL_INTEGRATION_WORKLOAD_PRIVATE_KEY=" + integrationKey.secret(),
		"SCHOOL_REGISTRY_READ_GRANTS=" + jsonText(t, []any{map[string]any{"key": directoryKey.config, "schoolIds": []string{school, other}}}),
		"SCHOOL_REGISTRY_RENAME_KEYS=",
		"SCHOOL_PLATFORM_PROJECT_ID=" + projectID,
		"SCHOOL_REGISTRY_VERIFY_AUDIENCE=platform",
		"SCHOOL_REGISTRY_VERIFY_ISSUER=" + registrationKey.config.Issuer,
		"SCHOOL_REGISTRY_VERIFY_SUBJECT=" + registrationKey.config.Subject,
		"SCHOOL_REGISTRY_VERIFY_KEY_ID=" + registrationKey.config.KeyID,
		"SCHOOL_REGISTRY_VERIFY_PRIVATE_KEY=" + registrationKey.secret(),
		"SCHOOL_REGISTRY_STATUS_KEYS=" + jsonText(t, []core.WorkloadKeyConfig{statusKey.config}),
		"SCHOOL_RECEIPT_PUBLISHERS=" + jsonText(t, []any{map[string]any{"operation": "status", "origin": platform.URL, "projectId": projectID, "schoolId": school, "keyId": receiptKey.config.KeyID, "privateKey": receiptKey.secret(), "audience": "platform", "issuer": receiptKey.config.Issuer, "subject": receiptKey.config.Subject}}),
	}
	runChild(t, ctx, schoolBin, schoolEnv, "migrate")
	runChild(t, ctx, schoolBin, schoolEnv, "register-school", school, "school-"+school, "Lifecycle school")
	runChild(t, ctx, schoolBin, schoolEnv, "register-school", other, "school-"+other, "Unrelated school")
	runChild(t, ctx, schoolBin, schoolEnv, "register-school", pendingTenant, "school-"+pendingTenant, "Pending school")
	pendingState, err := lookup(ctx, pendingTenant)
	must(t, err)
	if pendingState.Active || pendingState.Generation != 1 {
		t.Fatal("School registration activated technical access", pendingState)
	}
	startSchool := func() *exec.Cmd {
		cmd := exec.CommandContext(ctx, schoolBin)
		cmd.Env = append(os.Environ(), schoolEnv...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		must(t, cmd.Start())
		t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
		waitFor(t, ctx, 15*time.Second, func() bool {
			probe, err := http.NewRequestWithContext(ctx, http.MethodGet, schoolOrigin+"/health/ready", nil)
			if err != nil {
				return false
			}
			response, err := (&http.Client{Timeout: time.Second}).Do(probe)
			if err != nil {
				return false
			}
			defer response.Body.Close()
			return response.StatusCode == http.StatusNoContent
		})
		return cmd
	}
	schoolProcess := startSchool()
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	type cookies map[string]*http.Cookie
	call := func(method, path, body, proof string, jar cookies, want int) cookies {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, schoolOrigin+path, strings.NewReader(body))
		must(t, err)
		req.Header.Set("Origin", browserOrigin)
		req.Header.Set("Content-Type", "application/json")
		if proof != "" {
			req.Header.Set("Authorization", "Recovery "+proof)
		}
		for _, cookie := range jar {
			req.AddCookie(cookie)
		}
		if cookie := jar["gh_csrf"]; cookie != nil {
			req.Header.Set("X-CSRF-Token", cookie.Value)
		}
		resp, err := client.Do(req)
		must(t, err)
		defer resp.Body.Close()
		_, err = io.Copy(io.Discard, resp.Body)
		must(t, err)
		if resp.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d", method, path, resp.StatusCode, want)
		}
		result := cookies{}
		for name, c := range jar {
			result[name] = c
		}
		for _, c := range resp.Cookies() {
			result[c.Name] = c
		}
		return result
	}
	login := func(id string, want int) cookies {
		return call("POST", "/identity/public/auth/login", jsonText(t, map[string]string{"identifier": id + "@example.test", "password": password}), "", nil, want)
	}
	me := func(jar cookies, want int) { call("GET", "/identity/protected/auth/me", "", "", jar, want) }
	mailbox := func(jar cookies, want int) { call("GET", "/integrations/protected/connections", "", "", jar, want) }
	refresh := func(jar cookies, want int) { call("POST", "/identity/public/auth/refresh", "", "", jar, want) }
	active, unrelated := login(accountID, 200), login(otherAccount, 200)
	me(active, 200)
	mailbox(active, 200)
	me(unrelated, 200)
	if _, err = integrationModule.Client().ListConnections(ctx, school, personID.String()); err != nil {
		t.Fatal("active direct mailbox listing failed", err)
	}
	// Test known proofs at generation 1 independently of asynchronous email.
	issue := func(purpose entity.TokenPurpose, generation int64) string {
		secret, err := secrets.NewSecret(32)
		must(t, err)
		hash, err := secrets.Digest(secret, 32)
		must(t, err)
		version := int64(1)
		now := time.Now().UTC()
		must(t, tr.Issue(ctx, entity.PasswordToken{TokenHash: hash, AccountID: accountID, Purpose: purpose, AccountVersion: &version, SessionGeneration: generation, CreatedAt: now, ExpiresAt: now.Add(time.Hour)}))
		return secret
	}
	proof := issue(entity.PasswordReset, 1)
	call("GET", "/identity/public/auth/recovery/validate", "", proof, nil, 200)
	grantJar := call("POST", "/identity/public/auth/recovery/exchange", "", proof, nil, 200)
	if grantJar["__Secure-gh_reset"] == nil {
		t.Fatal("missing reset grant")
	}
	oldProof := issue(entity.PasswordReset, 1)
	call("GET", "/identity/public/auth/reset-password/status", "", "", grantJar, 200)
	// One approved Internal Tool execution now changes both owning services.
	transition := func(expected, target string) {
		t.Helper()
		runChild(t, ctx, toolBin, []string{"LIFECYCLE_EXECUTE=true", "LIFECYCLE_SCHOOL_ID=" + school, "LIFECYCLE_SCHOOL_ORIGIN=" + schoolOrigin, "LIFECYCLE_DIRECTORY_ID=" + readerID, "LIFECYCLE_DIRECTORY_PRIVATE=" + directoryKey.secret(), "LIFECYCLE_STATUS_PRIVATE=" + statusKey.secret(), "LIFECYCLE_EXPECTED=" + expected, "LIFECYCLE_TARGET=" + target, "LIFECYCLE_PLATFORM_ORIGIN=" + platform.URL, "LIFECYCLE_PROJECT_ID=" + projectID, "LIFECYCLE_REGISTRY_PRIVATE=" + tenantKey.secret()}, "-test.run=^TestLiveSchoolLifecycleExecution$", "-test.v", "-test.timeout=45s")
	}
	transition("ACTIVE", "DISABLED")
	state, err := lookup(ctx, school)
	must(t, err)
	if state.Active || state.Generation != 2 {
		t.Fatal("disable generation", state)
	}
	login(accountID, 401)
	me(active, 403)
	mailbox(active, 403)
	refresh(active, 401)
	me(unrelated, 200)
	mailbox(unrelated, 200)
	call("GET", "/identity/public/auth/recovery/validate", "", oldProof, nil, 401)
	call("GET", "/identity/public/auth/reset-password/status", "", "", grantJar, 401)
	call("POST", "/identity/public/auth/forgot-password", jsonText(t, map[string]string{"email": accountID + "@example.test"}), "", nil, 202)
	var count int64
	must(t, db.Raw("SELECT count(*) FROM identity.invitations WHERE account_id=?", accountID).Scan(&count).Error)
	if count != 0 {
		t.Fatal("disabled school queued reset mail")
	}
	if _, err = integrationModule.Client().ListConnections(ctx, school, personID.String()); err == nil {
		t.Fatal("direct Integration client bypassed registry")
	}
	transition("DISABLED", "ACTIVE")
	state, err = lookup(ctx, school)
	must(t, err)
	if !state.Active || state.Generation != 2 {
		t.Fatal("activation generation", state)
	}
	me(active, 403)
	refresh(active, 401)
	mailbox(active, 403)
	call("GET", "/identity/public/auth/recovery/validate", "", oldProof, nil, 401)
	call("GET", "/identity/public/auth/reset-password/status", "", "", grantJar, 401)
	call("POST", "/identity/public/auth/reset-password", jsonText(t, map[string]string{"newPassword": "Rejected-password-456"}), "", grantJar, 401)
	fresh := login(accountID, 200)
	me(fresh, 200)
	mailbox(fresh, 200)
	// Physical revocation is tested only after proving stale sessions fail
	// logically without the reconciliation worker.
	worker := reconcile.New(sessions.NewTenantSessions(db), lookup, nil)
	must(t, worker.Step(ctx))
	must(t, db.Raw("SELECT count(*) FROM identity.sessions WHERE account_id=? AND session_generation=1 AND revoked_at IS NOT NULL", accountID).Scan(&count).Error)
	if count != 1 {
		t.Fatal("old session not durably revoked", count)
	}
	me(fresh, 200)
	me(unrelated, 200)
	call("GET", "/identity/public/auth/recovery/validate", "", issue(entity.PasswordReset, 2), nil, 200)

	// Confirm actual signed relay retries after an acknowledgment failure;
	// receipt storage stays immutable and duplicate delivery is idempotent.
	waitFor(t, ctx, 45*time.Second, func() bool {
		var n int64
		err := db.Raw("SELECT count(*) FROM audit.mutation_receipts WHERE project_id=? AND tenant_id=?", projectID, school).Scan(&n).Error
		return err == nil && n == 2 && receiptAttempts.Load() >= 3
	})
	raw := jsonText(t, map[string]any{"resourceType": "school", "resourceId": school, "operation": "DISABLE", "pageNumber": 1, "rowSize": 25})
	req, err := http.NewRequestWithContext(ctx, "POST", platform.URL+receiptPath+"/search", bytes.NewBufferString(raw))
	must(t, err)
	token, err := core.SignWorkload(readerKey.config.KeyID, readerKey.config.Issuer, readerKey.private, core.WorkloadClaims{Subject: readerKey.config.Subject, Audience: "platform", Scopes: readerKey.config.Scopes, TargetScope: "TENANT", TargetProjectID: projectID, TargetTenantID: school, RequestMethod: "POST", RequestURI: receiptPath + "/search", ExpiresAt: time.Now().Add(time.Minute)})
	must(t, err)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	must(t, err)
	defer resp.Body.Close()
	var page struct {
		Success bool `json:"success"`
		Data    struct {
			Records []struct {
				ProjectID       string `json:"projectId"`
				TenantID        string `json:"tenantId"`
				Operation       string `json:"operation"`
				PreviousVersion string `json:"previousVersion"`
			} `json:"records"`
		} `json:"data"`
	}
	must(t, json.NewDecoder(resp.Body).Decode(&page))
	if resp.StatusCode != 200 || !page.Success || len(page.Data.Records) != 1 || page.Data.Records[0].ProjectID != projectID || page.Data.Records[0].TenantID != school || page.Data.Records[0].Operation != "DISABLE" || page.Data.Records[0].PreviousVersion != "1" {
		t.Fatal("incorrect filtered receipt", resp.StatusCode, page)
	}
	// Revocation and regrant must not restore a previously issued credential.
	var readerWorkload string
	must(t, db.Raw("SELECT workload_id::text FROM registry.workload_keys WHERE key_id=?", readerKey.config.KeyID).Scan(&readerWorkload).Error)
	if readerWorkload == "" {
		t.Fatal("missing receipt reader workload")
	}
	must(t, db.Exec("DELETE FROM registry.workload_grants WHERE workload_id=? AND target_project_id=? AND target_tenant_id=? AND capability='audit.receipt.read'", readerWorkload, projectID, school).Error)
	checkReceiptAccess := func(credential string, expected int) {
		t.Helper()
		request, err := http.NewRequestWithContext(ctx, "POST", platform.URL+receiptPath+"/search", bytes.NewBufferString(raw))
		must(t, err)
		request.Header.Set("Authorization", "Bearer "+credential)
		request.Header.Set("Content-Type", "application/json")
		response, err := client.Do(request)
		must(t, err)
		defer response.Body.Close()
		if response.StatusCode != expected {
			t.Fatalf("receipt access: got %d, want %d", response.StatusCode, expected)
		}
	}
	checkReceiptAccess(token, 403)
	must(t, db.Exec("INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability) VALUES(?,?,?,?,'TENANT','audit.receipt.read')", uuid.NewString(), readerWorkload, projectID, school).Error)
	checkReceiptAccess(token, 403)
	// Credentials use whole-second issuance times; a fresh credential is
	// accepted after the new grant's precise creation timestamp.
	waitFor(t, ctx, 5*time.Second, func() bool {
		var ready bool
		err := db.Raw("SELECT created_at <= date_trunc('second',now()) FROM registry.workload_grants WHERE workload_id=? AND target_project_id=? AND target_tenant_id=? AND capability='audit.receipt.read'", readerWorkload, projectID, school).Scan(&ready).Error
		return err == nil && ready
	})
	reissued, err := core.SignWorkload(readerKey.config.KeyID, readerKey.config.Issuer, readerKey.private, core.WorkloadClaims{
		Subject: readerKey.config.Subject, Audience: "platform", Scopes: readerKey.config.Scopes,
		TargetScope: "TENANT", TargetProjectID: projectID, TargetTenantID: school,
		RequestMethod: "POST", RequestURI: receiptPath + "/search", ExpiresAt: time.Now().Add(time.Minute),
	})
	must(t, err)
	checkReceiptAccess(reissued, 200)
	// School process availability must no longer control Platform tenant state.
	must(t, schoolProcess.Process.Kill())
	_ = schoolProcess.Wait()
	if _, err = integrationModule.Client().ListConnections(ctx, school, personID.String()); err != nil {
		t.Fatal("School outage blocked direct Platform operation", err)
	}
	state, err = lookup(ctx, school)
	must(t, err)
	if !state.Active || state.Generation != 2 {
		t.Fatal("School outage changed authoritative tenant state", state)
	}
	_ = startSchool()
	me(fresh, 200)
	me(unrelated, 200)
	mailbox(fresh, 200)
}
