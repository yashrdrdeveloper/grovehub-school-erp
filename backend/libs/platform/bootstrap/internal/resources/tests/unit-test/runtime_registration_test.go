package bootstrap_test

import (
	"context"
	"testing"

	"grovehub/libs/platform/bootstrap"
)

func TestRuntimeRegistrationBuild(t *testing.T) {
	service := bootstrap.NewBootstrap(func(_ context.Context, input int) (testRuntime, error) {
		return testRuntime{value: input + 1}, nil
	})
	result, err := service.Build(context.Background(), 41)
	if err != nil || result.value != 42 {
		t.Fatalf("unexpected runtime: %+v, %v", result, err)
	}
}

type testRuntime struct{ value int }

func (testRuntime) Routes() bootstrap.Routes                     { return nil }
func (testRuntime) Start(context.Context, context.Context) error { return nil }
func (testRuntime) Ready(context.Context) error                  { return nil }
func (testRuntime) Close(context.Context) error                  { return nil }
