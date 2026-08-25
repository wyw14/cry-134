package pump

import (
	"sync"
	"time"
)

type Unit struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Stage       int       `json:"stage"`
	Running     bool      `json:"running"`
	Direction   string    `json:"direction"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type State struct {
	mu    sync.RWMutex
	units map[string]Unit
}

func NewState(ids ...string) *State {
	units := map[string]Unit{}
	for _, id := range ids {
		units[id] = Unit{ID: id}
	}
	return &State{units: units}
}

func (s *State) Put(unit Unit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.units[unit.ID] = unit
}

func (s *State) Get(id string) (Unit, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	unit, ok := s.units[id]
	return unit, ok
}

func (s *State) All() []Unit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Unit, 0, len(s.units))
	for _, unit := range s.units {
		result = append(result, unit)
	}
	return result
}

func (s *State) StopGeneration(operationID string, generation int64) []Unit {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := []Unit{}
	for id, unit := range s.units {
		if unit.OperationID == operationID && unit.Generation == generation && unit.Running {
			unit.Running = false
			unit.UpdatedAt = time.Now().UTC()
			s.units[id] = unit
			result = append(result, unit)
		}
	}
	return result
}
