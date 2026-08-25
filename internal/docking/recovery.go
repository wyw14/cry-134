package docking

import (
	"errors"

	"drydock/internal/journal"
	"drydock/internal/model"
)

type Recovery struct {
	state *State
}

func NewRecovery(state *State) *Recovery {
	return &Recovery{state: state}
}

func (r *Recovery) Load(replayed journal.Replayed) {
	copyMap := map[string]model.Operation{}
	for id, operation := range replayed.Operations {
		if operation.Phase == model.Supported && operation.SupportedProof == "" {
			operation = operation.WithAlarm("support proof missing after recovery", operation.UpdatedAt).Advance(model.Suspended, operation.UpdatedAt)
		}
		if operation.Phase == model.Complete && operation.DryProof == "" {
			operation = operation.WithAlarm("caisson proof missing after recovery", operation.UpdatedAt).Advance(model.Suspended, operation.UpdatedAt)
		}
		copyMap[id] = operation
	}
	r.state.Replace(copyMap)
}

func (r *Recovery) Require(id string) (model.Operation, error) {
	operation, ok := r.state.Get(id)
	if !ok {
		return model.Operation{}, errors.New("operation was not recovered")
	}
	return operation, nil
}

func (r *Recovery) All() []model.Operation {
	return r.state.All()
}
