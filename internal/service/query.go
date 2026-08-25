package service

import (
	"sort"

	"drydock/internal/model"
)

type Overview struct {
	Operations []model.Operation `json:"operations"`
	Equipment  []model.Equipment `json:"equipment"`
	Interlocks []model.Interlock `json:"interlocks"`
	Incidents  []model.Incident  `json:"incidents"`
}

func (r *Runtime) Overview() Overview {
	operations := r.Operations()
	equipment := r.Equipment()
	interlocks := []model.Interlock{}
	for _, operation := range operations {
		interlocks = append(interlocks, r.permitInterlocks.Snapshot(operation)...)
	}
	incidents := r.Incidents()
	sort.Slice(operations, func(i, j int) bool { return operations[i].StartedAt.Before(operations[j].StartedAt) })
	sort.Slice(equipment, func(i, j int) bool { return equipment[i].ID < equipment[j].ID })
	sort.Slice(interlocks, func(i, j int) bool {
		if interlocks[i].Name == interlocks[j].Name {
			return interlocks[i].CheckedAt.Before(interlocks[j].CheckedAt)
		}
		return interlocks[i].Name < interlocks[j].Name
	})
	sort.Slice(incidents, func(i, j int) bool { return incidents[i].RecordedAt.Before(incidents[j].RecordedAt) })
	return Overview{Operations: operations, Equipment: equipment, Interlocks: interlocks, Incidents: incidents}
}

func (r *Runtime) Operations() []model.Operation {
	return r.dockingState.All()
}

func (r *Runtime) Equipment() []model.Equipment {
	return r.equipment.All()
}

func (r *Runtime) Incidents() []model.Incident {
	r.incidentMu.RLock()
	defer r.incidentMu.RUnlock()
	return append([]model.Incident(nil), r.incidents...)
}
