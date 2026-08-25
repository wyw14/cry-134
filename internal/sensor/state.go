package sensor

import (
	"sync"
	"time"
)

type Sample struct {
	SensorID string    `json:"sensor_id"`
	SourceID string    `json:"source_id"`
	Kind     string    `json:"kind"`
	Revision string    `json:"revision"`
	Value    float64   `json:"value"`
	At       time.Time `json:"at"`
}

type State struct {
	mu        sync.RWMutex
	samples   map[string]Sample
	revisions map[string]string
}

func NewState() *State {
	return &State{samples: map[string]Sample{}, revisions: map[string]string{}}
}

func (s *State) Put(sample Sample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples[sample.SensorID] = sample
	s.revisions[sample.Kind] = sample.Revision
}

func (s *State) Latest(sensorID string) (Sample, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sample, ok := s.samples[sensorID]
	return sample, ok
}

func (s *State) ByKind(kind string) []Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []Sample{}
	for _, sample := range s.samples {
		if sample.Kind == kind {
			result = append(result, sample)
		}
	}
	return result
}

func (s *State) Revision(kind string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.revisions[kind]
}

func (s *State) ResetKind(kind, revision string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, sample := range s.samples {
		if sample.Kind == kind {
			delete(s.samples, id)
		}
	}
	s.revisions[kind] = revision
}
