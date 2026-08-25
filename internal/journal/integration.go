package journal

import (
	"encoding/json"
	"time"

	"drydock/internal/model"
	"github.com/google/uuid"
)

type EvidenceWriter struct {
	log *Store
}

func NewEvidenceWriter(log *Store) *EvidenceWriter {
	return &EvidenceWriter{log: log}
}

func (w *EvidenceWriter) Write(operation model.Operation, evidence model.Evidence) error {
	payload, err := json.Marshal(evidence)
	if err != nil {
		return err
	}
	return w.log.Append(Record{ID: uuid.NewString(), Type: "evidence", AggregateID: operation.ID, Generation: operation.Generation, Payload: payload})
}

func (w *EvidenceWriter) Incident(operationID, severity, message string) (model.Incident, error) {
	incident := model.Incident{ID: uuid.NewString(), OperationID: operationID, Severity: severity, Message: message, RecordedAt: time.Now().UTC()}
	payload, err := json.Marshal(incident)
	if err != nil {
		return incident, err
	}
	err = w.log.Append(Record{ID: incident.ID, Type: "incident", AggregateID: operationID, Payload: payload})
	return incident, err
}
