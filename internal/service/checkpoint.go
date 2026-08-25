package service

import (
	"time"

	"drydock/internal/journal"
	"drydock/internal/model"
	"github.com/google/uuid"
)

func (r *Runtime) Checkpoint() error {
	operations := make(map[string]model.Operation)
	for _, operation := range r.dockingState.All() {
		operations[operation.ID] = operation
	}
	lease, _ := r.culvertCoordinator.Active()
	permits := r.permitState.All()
	permitSnapshots := make([]journal.PermitSnapshot, 0, len(permits))
	for _, value := range permits {
		permitSnapshots = append(permitSnapshots, journal.PermitSnapshot{ID: value.ID, OperationID: value.OperationID, Generation: value.Generation, Kind: value.Kind, Revision: value.Revision, Granted: value.Granted, Reason: value.Reason, GrantedAt: value.GrantedAt})
	}
	snapshot := journal.RuntimeSnapshot{Operations: operations, Culvert: journal.LeaseSnapshot{ID: lease.ID, OperationID: lease.OperationID, Generation: lease.Generation, Direction: lease.Direction, Fence: lease.Fence, ExpiresAt: lease.ExpiresAt}, Permits: permitSnapshots, SupportHolds: r.supportRegistry.Holds(), CapturedAt: time.Now().UTC()}
	payload, err := journal.EncodeSnapshot(snapshot)
	if err != nil {
		return err
	}
	if err := r.snapshots.Save(snapshot); err != nil {
		return err
	}
	return r.log.Append(journal.Record{ID: uuid.NewString(), Type: "runtime-snapshot", Payload: payload})
}

func (r *Runtime) HasAtomicSnapshot() bool {
	return r.snapshots.Exists()
}

func (r *Runtime) LoadAtomicSnapshot() (journal.RuntimeSnapshot, error) {
	var snapshot journal.RuntimeSnapshot
	err := r.snapshots.Load(&snapshot)
	return snapshot, err
}
