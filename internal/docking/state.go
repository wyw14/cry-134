package docking

import (
	"sync"
	"time"

	"drydock/internal/model"
)

type State struct {
	mu         sync.RWMutex
	operations map[string]model.Operation
}

func NewState() *State {
	return &State{operations: map[string]model.Operation{}}
}

func (s *State) Put(operation model.Operation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	operation.UpdatedAt = time.Now().UTC()
	s.operations[operation.ID] = operation
}

func (s *State) Get(id string) (model.Operation, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	operation, ok := s.operations[id]
	return operation, ok
}

func (s *State) All() []model.Operation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	operations := make([]model.Operation, 0, len(s.operations))
	for _, operation := range s.operations {
		operations = append(operations, operation)
	}
	return operations
}

func (s *State) Suspend(id, alarm string) (model.Operation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	operation, ok := s.operations[id]
	if !ok {
		return model.Operation{}, false
	}
	operation = operation.WithAlarm(alarm, time.Now().UTC()).Advance(model.Suspended, time.Now().UTC())
	s.operations[id] = operation
	return operation, true
}

func (s *State) Replace(operations map[string]model.Operation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.operations = operations
}
