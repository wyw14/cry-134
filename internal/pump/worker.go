package pump

import (
	"context"
	"time"
)

type Driver interface {
	Start(context.Context, Unit) error
	Stop(context.Context, Unit) error
}

type Worker struct {
	state  *State
	driver Driver
	delay  time.Duration
}

func NewWorker(state *State, driver Driver, delay time.Duration) *Worker {
	return &Worker{state: state, driver: driver, delay: delay}
}

func (w *Worker) Run(ctx context.Context, unit Unit, result chan<- error) {
	timer := time.NewTimer(w.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		result <- ctx.Err()
		return
	case <-timer.C:
	}
	if err := w.driver.Start(ctx, unit); err != nil {
		result <- err
		return
	}
	unit.Running = true
	unit.UpdatedAt = time.Now().UTC()
	w.state.Put(unit)
	result <- nil
}

func (w *Worker) Stop(ctx context.Context, unit Unit) error {
	if err := w.driver.Stop(ctx, unit); err != nil {
		return err
	}
	unit.Running = false
	unit.UpdatedAt = time.Now().UTC()
	w.state.Put(unit)
	return nil
}
