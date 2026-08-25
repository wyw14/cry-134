package permit

import "drydock/internal/model"

type Recovery struct {
	state *State
}

func NewRecovery(state *State) *Recovery {
	return &Recovery{state: state}
}

func (r *Recovery) Restore(operation model.Operation, permits []Permit) {
	for _, value := range permits {
		if value.OperationID == operation.ID && value.Generation == operation.Generation {
			r.state.Put(value)
		}
	}
}

func (r *Recovery) Safe(operation model.Operation) bool {
	for _, value := range r.state.All() {
		if value.OperationID == operation.ID && value.Generation == operation.Generation && value.Granted {
			if operation.Phase == model.Suspended || operation.Phase == model.Preparing {
				return false
			}
		}
	}
	return true
}

func (r *Recovery) Clear(operationID, reason string) int {
	return len(r.state.Revoke(operationID, reason))
}
