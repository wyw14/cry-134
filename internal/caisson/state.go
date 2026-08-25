package caisson

import (
	"sync"
	"time"
)

type Proof struct {
	OperationID  string    `json:"operation_id"`
	Generation   int64     `json:"generation"`
	CommandID    string    `json:"command_id"`
	Epoch        int64     `json:"epoch"`
	LatchClosed  bool      `json:"latch_closed"`
	SealPressure float64   `json:"seal_pressure"`
	LeakRate     float64   `json:"leak_rate"`
	RecordedAt   time.Time `json:"recorded_at"`
}

type State struct {
	mu            sync.RWMutex
	epoch         int64
	activeCommand string
	proof         Proof
	durable       bool
}

func NewState() *State {
	return &State{}
}

func (s *State) Begin(commandID string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.epoch++
	s.activeCommand = commandID
	s.proof = Proof{}
	s.durable = false
	return s.epoch
}

func (s *State) Accept(proof Proof) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if proof.CommandID != s.activeCommand || proof.Epoch != s.epoch {
		return false
	}
	s.proof = proof
	return true
}

func (s *State) MarkDurable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.durable = true
}

func (s *State) Current() (Proof, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.proof, s.durable
}
