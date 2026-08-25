package dock

import (
	"sync"
	"time"
)

type WaterState struct {
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Level       float64   `json:"level"`
	Target      float64   `json:"target"`
	Frozen      bool      `json:"frozen"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type State struct {
	mu      sync.RWMutex
	water   WaterState
	history []WaterState
}

func NewState() *State {
	return &State{history: []WaterState{}}
}

func (s *State) Set(value WaterState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.water = value
	s.history = append(s.history, value)
}

func (s *State) Current() WaterState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.water
}

func (s *State) History() []WaterState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]WaterState(nil), s.history...)
}

func (s *State) Freeze(operationID string, generation int64) WaterState {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.water.OperationID = operationID
	s.water.Generation = generation
	s.water.Frozen = true
	s.water.UpdatedAt = time.Now().UTC()
	s.history = append(s.history, s.water)
	return s.water
}

func (s *State) Unfreeze() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.water.Frozen = false
	s.water.UpdatedAt = time.Now().UTC()
}
