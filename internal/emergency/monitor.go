package emergency

import (
	"context"
	"errors"
	"math"

	"drydock/internal/model"
)

type Suspender interface {
	Suspend(context.Context, string, string) (model.Operation, error)
}

type Monitor struct {
	runtime     Suspender
	maximumTrim float64
	maximumHeel float64
}

func NewMonitor(runtime Suspender, maximumTrim, maximumHeel float64) *Monitor {
	return &Monitor{runtime: runtime, maximumTrim: maximumTrim, maximumHeel: maximumHeel}
}

func (m *Monitor) Observe(ctx context.Context, operation model.Operation, trim, heel float64) (model.Operation, error) {
	if math.Abs(trim) <= m.maximumTrim && math.Abs(heel) <= m.maximumHeel {
		return operation, nil
	}
	reason := "vessel attitude exceeded emergency limit"
	result, err := m.runtime.Suspend(ctx, operation.ID, reason)
	if err != nil {
		return operation, errors.Join(errors.New(reason), err)
	}
	return result, nil
}

func (m *Monitor) Limits() (float64, float64) {
	return m.maximumTrim, m.maximumHeel
}
