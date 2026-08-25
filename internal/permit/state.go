package permit

import (
	"sync"
	"time"
)

type Permit struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Kind        string    `json:"kind"`
	Revision    string    `json:"revision"`
	Granted     bool      `json:"granted"`
	Reason      string    `json:"reason"`
	GrantedAt   time.Time `json:"granted_at"`
}

type State struct {
	mu      sync.RWMutex
	permits map[string]Permit
}

func NewState() *State {
	return &State{permits: map[string]Permit{}}
}

func key(operationID, kind string) string {
	return operationID + ":" + kind
}

func (s *State) Put(value Permit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.permits[key(value.OperationID, value.Kind)] = value
}

func (s *State) Get(operationID, kind string) (Permit, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.permits[key(operationID, kind)]
	return value, ok
}

func (s *State) Revoke(operationID, reason string) []Permit {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := []Permit{}
	for k, value := range s.permits {
		if value.OperationID == operationID && value.Granted {
			value.Granted = false
			value.Reason = reason
			s.permits[k] = value
			values = append(values, value)
		}
	}
	return values
}

func (s *State) All() []Permit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Permit, 0, len(s.permits))
	for _, value := range s.permits {
		values = append(values, value)
	}
	return values
}
