package support

import (
	"encoding/json"
	"errors"
	"time"

	"drydock/internal/model"
	"github.com/google/uuid"
)

type EvidenceSink interface {
	Write(model.Operation, model.Evidence) error
}

type Coordinator struct {
	evaluator *Evaluator
	window    *Window
	sink      EvidenceSink
}

func NewCoordinator(evaluator *Evaluator, window *Window, sink EvidenceSink) *Coordinator {
	return &Coordinator{evaluator: evaluator, window: window, sink: sink}
}

func (c *Coordinator) Commit(operation model.Operation, distribution Distribution) (model.Operation, error) {
	if err := c.evaluator.Evaluate(operation, distribution); err != nil {
		return operation, err
	}
	if !c.window.Observe(distribution, true) {
		return operation, errors.New("support evidence dwell is incomplete")
	}
	payload, err := json.Marshal(distribution)
	if err != nil {
		return operation, err
	}
	evidence := model.Evidence{ID: uuid.NewString(), OperationID: operation.ID, Generation: operation.Generation, Kind: "keel-load-distribution", SourceID: "support", Revision: distribution.Revision, Value: float64(len(payload)), RecordedAt: time.Now().UTC()}
	if err := c.sink.Write(operation, evidence); err != nil {
		return operation, err
	}
	operation.SupportedProof = evidence.ID
	return operation.Advance(model.Supported, evidence.RecordedAt), nil
}

func (c *Coordinator) CompleteChecks(loadErr, mooringErr error) error {
	return errors.Join(loadErr, mooringErr)
}

func (c *Coordinator) Reset() {
	c.window.Reset()
}
