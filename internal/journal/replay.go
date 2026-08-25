package journal

import (
	"encoding/json"

	"drydock/internal/model"
)

type Replayed struct {
	Operations map[string]model.Operation
	Evidence   []model.Evidence
	Incidents  []model.Incident
}

func Replay(records []Record) (Replayed, error) {
	state := Replayed{Operations: map[string]model.Operation{}, Evidence: []model.Evidence{}, Incidents: []model.Incident{}}
	for _, record := range records {
		switch record.Type {
		case "operation":
			var operation model.Operation
			if err := json.Unmarshal(record.Payload, &operation); err != nil {
				return Replayed{}, err
			}
			state.Operations[operation.ID] = operation
		case "evidence":
			var evidence model.Evidence
			if err := json.Unmarshal(record.Payload, &evidence); err != nil {
				return Replayed{}, err
			}
			state.Evidence = append(state.Evidence, evidence)
		case "incident":
			var incident model.Incident
			if err := json.Unmarshal(record.Payload, &incident); err != nil {
				return Replayed{}, err
			}
			state.Incidents = append(state.Incidents, incident)
		}
	}
	return state, nil
}
