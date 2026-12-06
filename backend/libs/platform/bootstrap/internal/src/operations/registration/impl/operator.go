package impl

import (
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
	"grovehub/libs/platform/command"
)

type OperatorRegistration[D any] struct {
	ServiceName      string
	RegisterCommands func(command.Database[D]) map[string]command.Command
	MigrationPlan    contracts.Migration[D]
}

var _ contracts.Service[any] = OperatorRegistration[any]{}

func NewOperator[D any](name string, commands func(command.Database[D]) map[string]command.Command, migration contracts.Migration[D]) contracts.Service[D] {
	return OperatorRegistration[D]{ServiceName: name, RegisterCommands: commands, MigrationPlan: migration}
}

func (registration OperatorRegistration[D]) Name() string { return registration.ServiceName }

func (registration OperatorRegistration[D]) Commands(db command.Database[D]) map[string]command.Command {
	if registration.RegisterCommands == nil {
		return nil
	}
	return registration.RegisterCommands(db)
}

func (registration OperatorRegistration[D]) Migration() contracts.Migration[D] {
	return registration.MigrationPlan
}
