package vessel

import (
	"errors"

	"drydock/internal/model"
)

type Guard struct {
	state *State
}

func NewGuard(state *State) *Guard {
	return &Guard{state: state}
}

func (g *Guard) Check(operation model.Operation, maxTrim, maxHeel float64) error {
	attitude := g.state.Attitude()
	if attitude.OperationID != operation.ID || attitude.Generation != operation.Generation {
		return errors.New("attitude evidence belongs to another operation generation")
	}
	if len(attitude.IndependentSources) < 2 {
		return errors.New("attitude evidence is not independent")
	}
	if attitude.Trim > maxTrim || attitude.Trim < -maxTrim || attitude.Heel > maxHeel || attitude.Heel < -maxHeel {
		return errors.New("vessel attitude is outside support limits")
	}
	return nil
}

func (g *Guard) Snapshot() Attitude {
	return g.state.Attitude()
}
