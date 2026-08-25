package pump

import (
	"context"
	"errors"

	"drydock/internal/model"
)

type Recovery struct {
	dispatcher *Dispatcher
	state      *State
}

func NewRecovery(dispatcher *Dispatcher, state *State) *Recovery {
	return &Recovery{dispatcher: dispatcher, state: state}
}

func (r *Recovery) Resume(ctx context.Context, operation model.Operation, supportHold bool) error {
	if supportHold {
		return errors.New("support hold blocks pump recovery")
	}
	units := []string{}
	for _, unit := range r.state.All() {
		if unit.OperationID == operation.ID && unit.Generation == operation.Generation {
			units = append(units, unit.ID)
		}
	}
	if len(units) == 0 {
		return nil
	}
	if operation.Phase == model.Dewatering {
		return r.dispatcher.Dewater(ctx, operation, units)
	}
	if operation.Phase == model.Flooding || operation.Phase == model.Refloating {
		return r.dispatcher.Flood(ctx, operation, units)
	}
	return nil
}

func (r *Recovery) Halt(ctx context.Context, operation model.Operation) error {
	return r.dispatcher.Halt(ctx, operation)
}
