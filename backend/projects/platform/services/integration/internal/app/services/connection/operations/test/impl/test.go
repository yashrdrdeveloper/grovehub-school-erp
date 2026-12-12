package impl

import (
	"context"
	"grovehub/libs/core/utils"
	connectiondto "grovehub/services/integration/internal/app/dto/connection"
	providerhelpers "grovehub/services/integration/internal/app/providers/helpers"
	testcontract "grovehub/services/integration/internal/app/services/connection/operations/test"
	"grovehub/services/integration/internal/app/services/connection/operations/test/strategies"
)

type TestOperation struct{ strategy strategies.Strategy }

func New(strategy strategies.Strategy) testcontract.TestOperation {
	return &TestOperation{strategy: strategy}
}

func (operation *TestOperation) RunTest(ctx context.Context, tenantID, id, direction string) (connectiondto.ConnectionTest, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return connectiondto.ConnectionTest{}, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.RunTest(ctx, tenantID, id, direction)
}

func (operation *TestOperation) ListTests(ctx context.Context, tenantID, id string) ([]connectiondto.ConnectionTest, error) {
	if utils.IsNull(operation) || utils.IsNull(operation.strategy) {
		return nil, providerhelpers.ErrProviderUnavailable
	}
	return operation.strategy.ListTests(ctx, tenantID, id)
}
