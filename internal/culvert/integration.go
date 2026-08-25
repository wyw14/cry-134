package culvert

import (
	"errors"

	"drydock/internal/model"
)

type Guard struct {
	coordinator *Coordinator
}

func NewGuard(coordinator *Coordinator) *Guard {
	return &Guard{coordinator: coordinator}
}

func (g *Guard) Verify(operation model.Operation, direction string) error {
	lease, ok := g.coordinator.Active()
	if !ok {
		return errors.New("culvert has no active lease")
	}
	if lease.OperationID != operation.ID || lease.Generation != operation.Generation {
		return errors.New("culvert lease generation mismatch")
	}
	if lease.Direction != direction {
		return errors.New("culvert direction mismatch")
	}
	return nil
}

func (g *Guard) Snapshot() (Lease, bool) {
	return g.coordinator.Active()
}
