package dock

import (
	"errors"

	"drydock/internal/model"
)

type OperationView struct {
	state *State
}

func NewOperationView(state *State) *OperationView {
	return &OperationView{state: state}
}

func (v *OperationView) Verify(operation model.Operation) error {
	water := v.state.Current()
	if water.OperationID != operation.ID || water.Generation != operation.Generation {
		return errors.New("water evidence generation mismatch")
	}
	if water.Frozen && operation.Phase != model.Suspended {
		return errors.New("water controls are frozen")
	}
	return nil
}

func (v *OperationView) Snapshot() WaterState {
	return v.state.Current()
}

func (v *OperationView) Suspend(operation model.Operation) model.Operation {
	v.state.Freeze(operation.ID, operation.Generation)
	return operation.Advance(model.Suspended, v.state.Current().UpdatedAt)
}

func (v *OperationView) Resume(operation model.Operation, phase model.Phase) model.Operation {
	v.state.Unfreeze()
	return operation.Advance(phase, v.state.Current().UpdatedAt)
}
