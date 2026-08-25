package pump

import (
	"context"
	"errors"

	"drydock/internal/model"
)

type Dispatcher struct {
	coordinator *Coordinator
}

func NewDispatcher(coordinator *Coordinator) *Dispatcher {
	return &Dispatcher{coordinator: coordinator}
}

func (d *Dispatcher) Dewater(ctx context.Context, operation model.Operation, units []string) error {
	if operation.Phase != model.Dewatering {
		return errors.New("operation is not in dewatering phase")
	}
	return d.coordinator.Start(ctx, Plan{OperationID: operation.ID, Generation: operation.Generation, Direction: "drain", Units: units})
}

func (d *Dispatcher) Flood(ctx context.Context, operation model.Operation, units []string) error {
	if operation.Phase != model.Flooding && operation.Phase != model.Refloating {
		return errors.New("operation is not in flooding phase")
	}
	return d.coordinator.Start(ctx, Plan{OperationID: operation.ID, Generation: operation.Generation, Direction: "flood", Units: units})
}

func (d *Dispatcher) Halt(ctx context.Context, operation model.Operation) error {
	return d.coordinator.Suspend(ctx, operation)
}
