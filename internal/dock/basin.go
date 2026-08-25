package dock

import (
	"errors"
	"math"
	"time"

	"drydock/internal/model"
)

type Basin struct {
	state   *State
	minimum float64
	maximum float64
}

func NewBasin(state *State, minimum, maximum float64) *Basin {
	return &Basin{state: state, minimum: minimum, maximum: maximum}
}

func (b *Basin) Observe(operation model.Operation, level float64, at time.Time) error {
	if math.IsNaN(level) || level < b.minimum || level > b.maximum {
		return errors.New("water level is outside sensor range")
	}
	current := b.state.Current()
	if current.Frozen && (current.OperationID != operation.ID || current.Generation != operation.Generation) {
		return errors.New("water state is frozen by another operation")
	}
	current.OperationID = operation.ID
	current.Generation = operation.Generation
	current.Level = level
	current.UpdatedAt = at
	b.state.Set(current)
	return nil
}

func (b *Basin) PlanTarget(operation model.Operation, target float64) (WaterState, error) {
	if target < b.minimum || target > b.maximum {
		return WaterState{}, errors.New("target level is outside basin limits")
	}
	current := b.state.Current()
	if current.OperationID != "" && (current.OperationID != operation.ID || current.Generation != operation.Generation) {
		return WaterState{}, errors.New("water state belongs to another operation")
	}
	current.OperationID = operation.ID
	current.Generation = operation.Generation
	current.Target = target
	current.UpdatedAt = time.Now().UTC()
	b.state.Set(current)
	return current, nil
}

func (b *Basin) AtTarget(tolerance float64) bool {
	current := b.state.Current()
	return math.Abs(current.Level-current.Target) <= tolerance
}
