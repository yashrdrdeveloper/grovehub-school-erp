package impl

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/launcher/internal/src/bootstrap"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/launcher/internal/src/config"
	serverimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/launcher/internal/src/server/impl"
	workload "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/launcher/internal/src/workload/impl"
	identitybootstrap "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/identity/bootstrap"
	integrationbootstrap "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/bootstrap"
	registrybootstrap "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/bootstrap"
	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	platformgateway "grovehub/libs/platform/gateway"
)

type builder struct {
	logger    *slog.Logger
	config    config.Config
	workload  config.Workload
	configErr error
}

var _ bootstrap.Bootstrap = (*builder)(nil)

func New(logger *slog.Logger) bootstrap.Bootstrap {
	configuration, workloadConfig, err := config.FromEnv()
	return NewWithConfig(logger, configuration, workloadConfig, err)
}

func NewWithConfig(logger *slog.Logger, configuration config.Config, workloadConfig config.Workload, configErr error) bootstrap.Bootstrap {
	if logger == nil {
		logger = slog.Default()
	}
	return &builder{logger: logger, config: configuration, workload: workloadConfig, configErr: configErr}
}

func (b *builder) Build(ctx context.Context) (bootstrap.Runtime, error) {
	if ctx == nil {
		return nil, platformbootstrap.ErrContextRequired
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if b.configErr != nil {
		return nil, fmt.Errorf("load School configuration: %w", b.configErr)
	}

	credentials, err := coregateway.NewEd25519Credentials([]coregateway.WorkloadKeyConfig{{
		KeyID: b.config.WorkloadKeyID, PublicKey: base64.RawURLEncoding.EncodeToString(b.workload.IncomingPublicKey),
		Issuer: b.config.WorkloadIssuer, Subject: b.config.WorkloadSubject,
		Scopes: b.workload.IncomingScopes, AllowDelegation: true,
	}})
	if err != nil {
		return nil, fmt.Errorf("configure School workload credentials: %w", err)
	}
	verifier := workload.New(credentials, b.config.WorkloadAudience)
	platformConfig := integrationbootstrap.PlatformWorkloadConfig{
		Origin: b.config.PlatformURL, ProjectID: b.config.PlatformProjectID,
		KeyID: b.config.PlatformWorkloadKeyID, Issuer: b.config.PlatformWorkloadIssuer,
		Subject: b.config.PlatformWorkloadSubject, Audience: b.config.PlatformWorkloadAudience,
		PrivateKey: ed25519.PrivateKey(b.workload.PlatformPrivateKey),
	}

	var runtimes []platformbootstrap.Runtime
	integration, err := integrationbootstrap.New().Build(ctx, integrationbootstrap.Dependencies{Platform: platformConfig, WorkloadVerifier: verifier})
	if err != nil {
		return nil, fmt.Errorf("build School Integration: %w", err)
	}
	runtimes = append(runtimes, integration)
	identity, err := identitybootstrap.New().Build(ctx, identitybootstrap.Dependencies{Integration: integration.IdentityClient(), WorkloadVerifier: verifier})
	if err != nil {
		return nil, closeAfterBuildFailure(runtimes, fmt.Errorf("build School Identity: %w", err))
	}
	runtimes = append(runtimes, identity)
	registry, err := registrybootstrap.New().Build(ctx, registrybootstrap.Dependencies{
		ProjectID: b.config.PlatformProjectID, Integration: integration.RegistryClient(), WorkloadVerifier: verifier,
	})
	if err != nil {
		return nil, closeAfterBuildFailure(runtimes, fmt.Errorf("build School Registry: %w", err))
	}
	runtimes = append(runtimes, registry)

	registered, err := platformbootstrap.CollectRoutes(runtimes)
	if err != nil {
		return nil, closeAfterBuildFailure(runtimes, fmt.Errorf("collect School routes: %w", err))
	}
	if err := verifier.SetRoutes(registered); err != nil {
		return nil, closeAfterBuildFailure(runtimes, fmt.Errorf("configure School route verification: %w", err))
	}
	gateway, err := platformgateway.New(platformgateway.Config{
		Routes: registered, Sessions: integration.SessionVerifier(), Origin: b.config.AllowedOrigin,
	})
	if err != nil {
		return nil, closeAfterBuildFailure(runtimes, fmt.Errorf("build School gateway: %w", err))
	}
	started := &atomic.Bool{}
	handler := applicationHandler(gateway, started)
	return &runtime{server: serverimpl.New(b.config.Address, handler, b.logger), runtimes: runtimes, started: started}, nil
}

func closeAfterBuildFailure(runtimes []platformbootstrap.Runtime, cause error) error {
	return errors.Join(cause, platformbootstrap.CloseAll(context.Background(), runtimes))
}

func applicationHandler(gateway http.Handler, started *atomic.Bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /ready", func(writer http.ResponseWriter, _ *http.Request) {
		if !started.Load() {
			http.Error(writer, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte("ready\n"))
	})
	mux.Handle("/", gateway)
	return mux
}
