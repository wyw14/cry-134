package emergency

import (
	"context"
	"errors"
	"time"

	"drydock/internal/model"
)

type FloodControl interface {
	Flood(context.Context, model.Operation, []string) error
	Halt(context.Context, model.Operation) error
}

type Refloat struct {
	pumps FloodControl
	units []string
}

func NewRefloat(pumps FloodControl, units ...string) *Refloat {
	return &Refloat{pumps: pumps, units: append([]string(nil), units...)}
}

func (r *Refloat) Start(ctx context.Context, operation model.Operation, supportHeld bool) (model.Operation, error) {
	if supportHeld {
		return operation, errors.New("support hold blocks refloat")
	}
	operation = operation.Advance(model.Refloating, time.Now().UTC())
	if err := r.pumps.Flood(ctx, operation, r.units); err != nil {
		return operation, err
	}
	return operation, nil
}

func (r *Refloat) Stop(ctx context.Context, operation model.Operation) error {
	return r.pumps.Halt(ctx, operation)
}
