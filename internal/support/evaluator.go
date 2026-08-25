package support

import (
	"errors"

	"drydock/internal/model"
	"drydock/internal/vessel"
)

type Evaluator struct {
	guard         *vessel.Guard
	maximumSpread float64
	maximumTrim   float64
	maximumHeel   float64
}

func NewEvaluator(guard *vessel.Guard, maximumSpread, maximumTrim, maximumHeel float64) *Evaluator {
	return &Evaluator{guard: guard, maximumSpread: maximumSpread, maximumTrim: maximumTrim, maximumHeel: maximumHeel}
}

func (e *Evaluator) Evaluate(operation model.Operation, distribution Distribution) error {
	if distribution.OperationID != operation.ID || distribution.Generation != operation.Generation {
		return errors.New("support distribution generation mismatch")
	}
	if !distribution.Balanced(e.maximumSpread) {
		return errors.New("keel block loads are not balanced")
	}
	return e.guard.Check(operation, e.maximumTrim, e.maximumHeel)
}

func (e *Evaluator) Limits() map[string]float64 {
	return map[string]float64{"load_spread": e.maximumSpread, "trim": e.maximumTrim, "heel": e.maximumHeel}
}
