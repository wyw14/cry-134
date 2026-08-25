package docking

import (
	"errors"

	"drydock/internal/model"
)

type Result struct {
	Operation    model.Operation
	LoadError    error
	MooringError error
}

func MergeResult(operation model.Operation, loadErr, mooringErr error) Result {
	result := Result{Operation: operation, LoadError: loadErr, MooringError: mooringErr}
	if err := result.Error(); err != nil {
		result.Operation = operation.WithAlarm(err.Error(), operation.UpdatedAt).Advance(model.Suspended, operation.UpdatedAt)
	} else {
		result.Operation = operation.Advance(model.Supported, operation.UpdatedAt)
	}
	return result
}

func (r Result) Error() error {
	return errors.Join(r.LoadError, r.MooringError)
}

func (r Result) Supported() bool {
	return r.Error() == nil && r.Operation.Phase == model.Supported
}
