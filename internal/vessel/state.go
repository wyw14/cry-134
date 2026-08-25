package vessel

import (
	"sync"
	"time"
)

type Attitude struct {
	OperationID        string    `json:"operation_id"`
	Generation         int64     `json:"generation"`
	Revision           string    `json:"revision"`
	Trim               float64   `json:"trim"`
	Heel               float64   `json:"heel"`
	MeanDraft          float64   `json:"mean_draft"`
	IndependentSources []string  `json:"independent_sources"`
	ObservedAt         time.Time `json:"observed_at"`
}

type BallastState struct {
	SourceTank string    `json:"source_tank"`
	TargetTank string    `json:"target_tank"`
	SourceOpen bool      `json:"source_open"`
	TargetOpen bool      `json:"target_open"`
	Flow       float64   `json:"flow"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type State struct {
	mu       sync.RWMutex
	attitude Attitude
	ballast  BallastState
}

func NewState() *State {
	return &State{}
}

func (s *State) SetAttitude(value Attitude) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attitude = value
}

func (s *State) Attitude() Attitude {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.attitude
}

func (s *State) SetBallast(value BallastState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ballast = value
}

func (s *State) Ballast() BallastState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ballast
}
