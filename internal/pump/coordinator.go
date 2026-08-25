package pump

import (
	"context"
	"errors"
	"sync"

	"drydock/internal/culvert"
	"drydock/internal/model"
)

type Plan struct {
	OperationID string
	Generation  int64
	Direction   string
	Units       []string
}

type Coordinator struct {
	mu      sync.Mutex
	state   *State
	worker  *Worker
	culvert *culvert.Coordinator
	cancel  context.CancelFunc
	done    chan struct{}
}

func NewCoordinator(state *State, worker *Worker, flow *culvert.Coordinator) *Coordinator {
	return &Coordinator{state: state, worker: worker, culvert: flow, done: closedChannel()}
}

func closedChannel() chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

func (c *Coordinator) Start(ctx context.Context, plan Plan) error {
	if len(plan.Units) == 0 {
		return errors.New("pump plan has no units")
	}
	lease, err := c.culvert.Open(ctx, plan.OperationID, plan.Generation, plan.Direction)
	if err != nil {
		return err
	}
	workerCtx, cancel := context.WithCancel(ctx)
	result := make(chan error, len(plan.Units))
	done := make(chan struct{})
	c.mu.Lock()
	if c.cancel != nil {
		c.cancel()
	}
	c.cancel = cancel
	c.done = done
	c.mu.Unlock()
	for stage, id := range plan.Units {
		unit, ok := c.state.Get(id)
		if !ok {
			cancel()
			c.culvert.Close(context.Background(), lease)
			return errors.New("pump unit is unknown")
		}
		unit.OperationID = plan.OperationID
		unit.Generation = plan.Generation
		unit.Direction = plan.Direction
		unit.Stage = stage + 1
		go c.worker.Run(workerCtx, unit, result)
	}
	go func() {
		defer close(done)
		for range plan.Units {
			<-result
		}
	}()
	return nil
}

func (c *Coordinator) Suspend(ctx context.Context, operation model.Operation) error {
	c.mu.Lock()
	cancel := c.cancel
	done := c.done
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	<-done
	var first error
	for _, unit := range c.state.StopGeneration(operation.ID, operation.Generation) {
		if err := c.worker.Stop(ctx, unit); err != nil && first == nil {
			first = err
		}
	}
	if lease, ok := c.culvert.Active(); ok && lease.OperationID == operation.ID && lease.Generation == operation.Generation {
		if err := c.culvert.Close(ctx, lease); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (c *Coordinator) State() []Unit {
	return c.state.All()
}
