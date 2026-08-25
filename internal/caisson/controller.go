package caisson

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Driver interface {
	Lock(context.Context, string, int64) error
	Unlock(context.Context, string, int64) error
}

type Controller struct {
	state  *State
	driver Driver
}

func NewController(state *State, driver Driver) *Controller {
	return &Controller{state: state, driver: driver}
}

func (c *Controller) Lock(ctx context.Context) (string, int64, error) {
	commandID := uuid.NewString()
	epoch := c.state.Begin(commandID)
	if err := c.driver.Lock(ctx, commandID, epoch); err != nil {
		return commandID, epoch, err
	}
	return commandID, epoch, nil
}

func (c *Controller) Acknowledge(operationID string, generation int64, commandID string, epoch int64, pressure, leak float64) error {
	proof := Proof{OperationID: operationID, Generation: generation, CommandID: commandID, Epoch: epoch, LatchClosed: true, SealPressure: pressure, LeakRate: leak, RecordedAt: time.Now().UTC()}
	if !c.state.Accept(proof) {
		return errors.New("caisson acknowledgement is stale")
	}
	return nil
}

func (c *Controller) Unlock(ctx context.Context) error {
	proof, _ := c.state.Current()
	return c.driver.Unlock(ctx, proof.CommandID, proof.Epoch)
}
