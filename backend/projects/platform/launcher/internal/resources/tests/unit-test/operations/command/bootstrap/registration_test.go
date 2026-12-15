package bootstrap_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/operations/command/bootstrap"
	databaseimpl "grovehub/launcher/internal/src/operations/command/database/impl"
	"grovehub/launcher/internal/src/operations/command/registry"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/command"
)

type strategy struct{}

func (strategy) Run(_ context.Context, args []string, output, _ io.Writer) int {
	_, _ = io.WriteString(output, args[0])
	return 0
}

func registration(name, operation string, runner command.Command) platformbootstrap.Registration[*gorm.DB] {
	return platformbootstrap.Registration[*gorm.DB]{
		ServiceName: name,
		RegisterCommands: func(command.Database[*gorm.DB]) map[string]command.Command {
			return map[string]command.Command{operation: runner}
		},
	}
}

func TestServiceCommandRegistration(t *testing.T) {
	service := registration("example", "example-command", strategy{})
	app, err := bootstrap.NewWithServices(databaseimpl.New(), strategy{}, []platformbootstrap.Service[*gorm.DB]{service})
	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if code := app.Run(context.Background(), []string{"example-command", "payload"}, &output, io.Discard); code != 0 || output.String() != "payload" {
		t.Fatalf("code=%d output=%q", code, output.String())
	}
}

func TestInvalidRegistration(t *testing.T) {
	var nilRegistration *platformbootstrap.Registration[*gorm.DB]
	for _, services := range [][]platformbootstrap.Service[*gorm.DB]{
		{nilRegistration},
		{registration("", "example", strategy{})},
		{registration("all", "example", strategy{})},
		{registration("example", "one", strategy{}), registration("example", "two", strategy{})},
		{registration("example", "serve", strategy{})},
		{registration("example", "migrate", strategy{})},
		{registration("example", "", strategy{})},
		{registration("example", "nil", nil)},
		{registration("one", "duplicate", strategy{}), registration("two", "duplicate", strategy{})},
	} {
		if app, err := bootstrap.NewWithServices(databaseimpl.New(), strategy{}, services); app != nil || err == nil {
			t.Fatalf("invalid registration accepted: %v", services)
		}
	}
}

func TestDispatchBootstrapFailure(t *testing.T) {
	var diagnostics bytes.Buffer
	code := bootstrap.Dispatch(context.Background(), nil, io.Discard, &diagnostics, func() (registry.Registry, error) {
		return nil, errors.New("invalid service registration")
	})
	if code != 1 || diagnostics.String() != "invalid service registration\n" {
		t.Fatalf("code=%d diagnostics=%q", code, diagnostics.String())
	}
}

func TestRegistrationRejectsMissingDependenciesAndInvalidMigration(t *testing.T) {
	if app, err := bootstrap.NewWithServices(nil, strategy{}, nil); app != nil || err == nil {
		t.Fatal("nil database was accepted")
	}
	if app, err := bootstrap.NewWithServices(databaseimpl.New(), nil, nil); app != nil || err == nil {
		t.Fatal("nil serve command was accepted")
	}
	invalidMigration := platformbootstrap.NewRegistration("example", nil, platformbootstrap.Migration[*gorm.DB]{
		Target: 99,
		Run:    func(context.Context, *gorm.DB) error { return nil },
	})
	if app, err := bootstrap.NewWithServices(databaseimpl.New(), strategy{}, []platformbootstrap.Service[*gorm.DB]{invalidMigration}); app != nil || err == nil {
		t.Fatal("migration with an invalid database target was accepted")
	}
}

func TestDispatchRejectsNilRegistry(t *testing.T) {
	var diagnostics bytes.Buffer
	if code := bootstrap.Dispatch(nil, nil, io.Discard, &diagnostics, func() (registry.Registry, error) {
		t.Fatal("registry builder ran without a process context")
		return nil, nil
	}); code != 1 {
		t.Fatalf("missing context exit code=%d", code)
	}
	code := bootstrap.Dispatch(context.Background(), nil, io.Discard, &diagnostics, func() (registry.Registry, error) {
		return nil, nil
	})
	if code != 1 || diagnostics.Len() == 0 {
		t.Fatalf("code=%d diagnostics=%q", code, diagnostics.String())
	}
}

func TestExecuteContextDispatchesServeThroughApplication(t *testing.T) {
	for _, key := range []string{"REGISTRY_DATABASE_URL", "INFRASTRUCTURE_DATABASE_URL", "FOUNDATION_DATABASE_URL", "INTEGRATION_DATABASE_URL", "IDENTITY_DATABASE_URL", "AUDIT_DATABASE_URL"} {
		t.Setenv(key, "")
	}
	t.Setenv("LOG_LEVEL", "info")
	var diagnostics bytes.Buffer
	if code := bootstrap.ExecuteContext(context.Background(), []string{"serve"}, io.Discard, &diagnostics); code != 1 {
		t.Fatalf("serve exit code=%d diagnostics=%q", code, diagnostics.String())
	}
}
