package permit

import (
	"errors"

	"drydock/internal/model"
)

type Interlocks struct {
	state *State
}

func NewInterlocks(state *State) *Interlocks {
	return &Interlocks{state: state}
}

func (i *Interlocks) Snapshot(operation model.Operation) []model.Interlock {
	result := []model.Interlock{}
	for _, kind := range []string{"dewatering", "support", "dry-access", "refloat"} {
		value, ok := i.state.Get(operation.ID, kind)
		allowed := ok && value.Granted && value.Generation == operation.Generation
		reason := "permit missing"
		if ok {
			reason = value.Reason
		}
		result = append(result, model.NewInterlock(kind, allowed, reason, operation.UpdatedAt))
	}
	return result
}

func (i *Interlocks) Check(operation model.Operation, kind string) error {
	value, ok := i.state.Get(operation.ID, kind)
	if !ok {
		return errors.New("interlock permit is missing")
	}
	if !value.Granted || value.Generation != operation.Generation {
		return errors.New("interlock permit is not active")
	}
	return nil
}

func (i *Interlocks) Revoke(operationID, reason string) []Permit {
	return i.state.Revoke(operationID, reason)
}
