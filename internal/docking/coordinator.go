package docking

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"drydock/internal/caisson"
	"drydock/internal/journal"
	"drydock/internal/model"
	"drydock/internal/permit"
	"drydock/internal/pump"
	"github.com/google/uuid"
)

type Coordinator struct {
	state   *State
	log     *journal.Store
	caisson *caisson.Coordinator
	permits *permit.Evaluator
	pumps   *pump.Dispatcher
}

func NewCoordinator(state *State, log *journal.Store, caissonCoordinator *caisson.Coordinator, permits *permit.Evaluator, pumps *pump.Dispatcher) *Coordinator {
	return &Coordinator{state: state, log: log, caisson: caissonCoordinator, permits: permits, pumps: pumps}
}

func (c *Coordinator) Create(vesselName string) (model.Operation, error) {
	if vesselName == "" {
		return model.Operation{}, errors.New("vessel name is required")
	}
	operation := model.NewOperation(uuid.NewString(), vesselName, time.Now().UTC())
	if err := c.persist(operation); err != nil {
		return model.Operation{}, err
	}
	c.state.Put(operation)
	return operation, nil
}

func (c *Coordinator) BeginDewatering(ctx context.Context, operation model.Operation, units []string) (model.Operation, error) {
	if _, err := c.caisson.CommitSeal(operation); err != nil {
		return operation, err
	}
	if _, err := c.permits.GrantDewatering(operation); err != nil {
		return operation, err
	}
	operation = operation.Advance(model.Dewatering, time.Now().UTC())
	if err := c.pumps.Dewater(ctx, operation, units); err != nil {
		return operation, err
	}
	if err := c.persist(operation); err != nil {
		return operation, err
	}
	c.state.Put(operation)
	return operation, nil
}

func (c *Coordinator) Suspend(ctx context.Context, id, alarm string) (model.Operation, error) {
	operation, ok := c.state.Suspend(id, alarm)
	if !ok {
		return model.Operation{}, errors.New("operation not found")
	}
	if err := c.pumps.Halt(ctx, operation); err != nil {
		return operation, err
	}
	if err := c.persist(operation); err != nil {
		return operation, err
	}
	return operation, nil
}

func (c *Coordinator) persist(operation model.Operation) error {
	payload, err := json.Marshal(operation)
	if err != nil {
		return err
	}
	return c.log.Append(journal.Record{ID: uuid.NewString(), Type: "operation", AggregateID: operation.ID, Generation: operation.Generation, Payload: payload})
}

func (c *Coordinator) State() *State {
	return c.state
}
