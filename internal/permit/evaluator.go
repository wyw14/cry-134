package permit

import (
	"errors"
	"time"

	"drydock/internal/caisson"
	"drydock/internal/dock"
	"drydock/internal/model"
	"drydock/internal/support"
	"drydock/internal/vessel"
	"github.com/google/uuid"
)

type Evaluator struct {
	state   *State
	caisson *caisson.PermitView
	water   *dock.OperationView
	support *support.Registry
	vessel  *vessel.Guard
}

func NewEvaluator(state *State, caissonView *caisson.PermitView, water *dock.OperationView, supports *support.Registry, vesselGuard *vessel.Guard) *Evaluator {
	return &Evaluator{state: state, caisson: caissonView, water: water, support: supports, vessel: vesselGuard}
}

func (e *Evaluator) GrantDewatering(operation model.Operation) (Permit, error) {
	if err := e.caisson.Verify(operation); err != nil {
		return Permit{}, err
	}
	if err := e.water.Verify(operation); err != nil {
		return Permit{}, err
	}
	permit := Permit{ID: uuid.NewString(), OperationID: operation.ID, Generation: operation.Generation, Kind: "dewatering", Revision: operation.SupportedProof, Granted: true, GrantedAt: time.Now().UTC()}
	e.state.Put(permit)
	return permit, nil
}

func (e *Evaluator) GrantSupport(operation model.Operation) (Permit, error) {
	if err := e.vessel.Check(operation, 0.25, 0.2); err != nil {
		return Permit{}, err
	}
	if err := e.support.Verify(operation); err != nil {
		return Permit{}, err
	}
	permit := Permit{ID: uuid.NewString(), OperationID: operation.ID, Generation: operation.Generation, Kind: "support", Revision: operation.SupportedProof, Granted: true, GrantedAt: time.Now().UTC()}
	e.state.Put(permit)
	return permit, nil
}

func (e *Evaluator) Require(operation model.Operation, kind string) error {
	value, ok := e.state.Get(operation.ID, kind)
	if !ok || !value.Granted {
		return errors.New("required permit is not granted")
	}
	if value.Generation != operation.Generation {
		return errors.New("permit generation mismatch")
	}
	return nil
}
