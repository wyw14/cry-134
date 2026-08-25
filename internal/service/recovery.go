package service

import (
	"context"
	"errors"

	"drydock/internal/culvert"
	"drydock/internal/journal"
	"drydock/internal/model"
	"drydock/internal/permit"
)

type Recovery struct {
	log         *journal.Store
	coordinator *Coordinator
}

func NewRecovery(log *journal.Store, coordinator *Coordinator) *Recovery {
	return &Recovery{log: log, coordinator: coordinator}
}

func (r *Recovery) Restore(ctx context.Context) error {
	records, err := r.log.Records()
	if err != nil {
		return err
	}
	replayed, err := journal.Replay(records)
	if err != nil {
		return err
	}
	snapshot, ok, err := journal.LatestSnapshot(records)
	if err != nil {
		return err
	}
	if !ok {
		if len(replayed.Operations) == 0 {
			return nil
		}
		return errors.New("runtime snapshot is missing")
	}
	for id, operation := range snapshot.Operations {
		replayed.Operations[id] = operation
	}
	operation := newestOperation(replayed.Operations)
	reason, held := snapshot.SupportHolds[operation.ID]
	lease := culvert.Lease{ID: snapshot.Culvert.ID, OperationID: snapshot.Culvert.OperationID, Generation: snapshot.Culvert.Generation, Direction: snapshot.Culvert.Direction, Fence: snapshot.Culvert.Fence, ExpiresAt: snapshot.Culvert.ExpiresAt}
	permits := make([]permit.Permit, 0, len(snapshot.Permits))
	for _, value := range snapshot.Permits {
		permits = append(permits, permit.Permit{ID: value.ID, OperationID: value.OperationID, Generation: value.Generation, Kind: value.Kind, Revision: value.Revision, Granted: value.Granted, Reason: value.Reason, GrantedAt: value.GrantedAt})
	}
	return r.coordinator.Recover(ctx, RecoveryPlan{Replayed: replayed, Lease: lease, Operation: operation, SupportHold: held, SupportReason: reason, Permits: permits})
}

func newestOperation(values map[string]model.Operation) model.Operation {
	var newest model.Operation
	for _, operation := range values {
		if operation.UpdatedAt.After(newest.UpdatedAt) {
			newest = operation
		}
	}
	return newest
}
