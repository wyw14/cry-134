package caisson

import (
	"errors"

	"drydock/internal/model"
)

type PermitView struct {
	state *State
}

func NewPermitView(state *State) *PermitView {
	return &PermitView{state: state}
}

func (v *PermitView) Verify(operation model.Operation) error {
	proof, durable := v.state.Current()
	if !durable {
		return errors.New("caisson proof is not durable")
	}
	if proof.OperationID != operation.ID || proof.Generation != operation.Generation {
		return errors.New("caisson proof generation mismatch")
	}
	if !proof.LatchClosed || proof.LeakRate > 0.2 {
		return errors.New("caisson does not meet seal limits")
	}
	return nil
}

func (v *PermitView) Current() (Proof, bool) {
	return v.state.Current()
}
