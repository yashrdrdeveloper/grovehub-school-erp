package test

import (
	"context"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
)

type TestOperation interface {
	RunTest(context.Context, string, string, string) (connectiondto.ConnectionTest, error)
	ListTests(context.Context, string, string) ([]connectiondto.ConnectionTest, error)
}
