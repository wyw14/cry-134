package vessel

import (
	"context"
	"errors"
	"math"
	"time"
)

type ValveDriver interface {
	Close(context.Context, string) error
	Open(context.Context, string) error
	Flow(context.Context, string) (float64, error)
}

type Coordinator struct {
	state  *State
	driver ValveDriver
}

func NewCoordinator(state *State, driver ValveDriver) *Coordinator {
	return &Coordinator{state: state, driver: driver}
}

func (c *Coordinator) Transfer(ctx context.Context, source, target string) error {
	if source == "" || target == "" || source == target {
		return errors.New("distinct ballast tanks are required")
	}
	current := BallastState{SourceTank: source, TargetTank: target, SourceOpen: true, UpdatedAt: time.Now().UTC()}
	c.state.SetBallast(current)
	// Isolate the source path, then confirm flow has returned to zero before energizing the target branch.
	if err := c.driver.Close(ctx, source); err != nil {
		return err
	}
	current.SourceOpen = false
	current.UpdatedAt = time.Now().UTC()
	c.state.SetBallast(current)
	flow, err := c.driver.Flow(ctx, source)
	if err != nil {
		return err
	}
	if math.Abs(flow) > 0.01 {
		return errors.New("source ballast flow has not stopped")
	}
	if err := c.driver.Open(ctx, target); err != nil {
		return err
	}
	current.TargetOpen = true
	current.Flow = flow
	current.UpdatedAt = time.Now().UTC()
	c.state.SetBallast(current)
	return nil
}

func (c *Coordinator) Stop(ctx context.Context) error {
	current := c.state.Ballast()
	first := c.driver.Close(ctx, current.SourceTank)
	second := c.driver.Close(ctx, current.TargetTank)
	current.SourceOpen = false
	current.TargetOpen = false
	current.Flow = 0
	current.UpdatedAt = time.Now().UTC()
	c.state.SetBallast(current)
	if first != nil {
		return first
	}
	return second
}
