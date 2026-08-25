package culvert

import (
	"context"
	"errors"
	"time"
)

type Driver interface {
	SetDirection(context.Context, string, int64) error
	Close(context.Context, int64) error
}

type Coordinator struct {
	manager *Manager
	driver  Driver
}

func NewCoordinator(manager *Manager, driver Driver) *Coordinator {
	return &Coordinator{manager: manager, driver: driver}
}

func (c *Coordinator) Open(ctx context.Context, operationID string, generation int64, direction string) (Lease, error) {
	lease, err := c.manager.Acquire(operationID, generation, direction, time.Now().UTC())
	if err != nil {
		return Lease{}, err
	}
	if err := c.driver.SetDirection(ctx, direction, lease.Fence); err != nil {
		c.manager.Release(lease)
		return Lease{}, err
	}
	return lease, nil
}

func (c *Coordinator) Close(ctx context.Context, lease Lease) error {
	if !c.manager.Release(lease) {
		return errors.New("culvert lease is stale")
	}
	return c.driver.Close(ctx, lease.Fence)
}

func (c *Coordinator) Active() (Lease, bool) {
	return c.manager.Active(time.Now().UTC())
}

func (c *Coordinator) Restore(lease Lease) {
	c.manager.Restore(lease)
}
