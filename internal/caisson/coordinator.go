package caisson

import (
	"errors"

	"drydock/internal/model"
)

type Coordinator struct {
	state  *State
	writer EvidenceSink
}

type EvidenceSink interface {
	Write(model.Operation, model.Evidence) error
}

func NewCoordinator(state *State, writer EvidenceSink) *Coordinator {
	return &Coordinator{state: state, writer: writer}
}

func (c *Coordinator) CommitSeal(operation model.Operation) (Proof, error) {
	proof, _ := c.state.Current()
	if proof.OperationID != operation.ID || proof.Generation != operation.Generation {
		return Proof{}, errors.New("caisson proof belongs to another operation")
	}
	if !proof.LatchClosed || proof.SealPressure < 2.0 || proof.LeakRate > 0.2 {
		return Proof{}, errors.New("caisson seal is incomplete")
	}
	evidence := model.Evidence{ID: proof.CommandID, OperationID: operation.ID, Generation: operation.Generation, Kind: "caisson-seal", SourceID: "caisson", Revision: proof.CommandID, Value: proof.LeakRate, RecordedAt: proof.RecordedAt}
	if err := c.writer.Write(operation, evidence); err != nil {
		return Proof{}, err
	}
	c.state.MarkDurable()
	return proof, nil
}

func (c *Coordinator) Sealed(operation model.Operation) bool {
	proof, durable := c.state.Current()
	return durable && proof.OperationID == operation.ID && proof.Generation == operation.Generation && proof.LatchClosed && proof.LeakRate <= 0.2
}

func (c *Coordinator) CompleteDewatering(operation model.Operation) (model.Operation, error) {
	proof, err := c.CommitSeal(operation)
	if err != nil {
		return operation, err
	}
	operation.DryProof = proof.CommandID
	return operation.Advance(model.Complete, proof.RecordedAt), nil
}
