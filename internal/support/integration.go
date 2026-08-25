package support

import (
	"errors"
	"sync"

	"drydock/internal/model"
)

type Registry struct {
	mu     sync.RWMutex
	latest map[string]Distribution
	holds  map[string]string
}

func NewRegistry() *Registry {
	return &Registry{latest: map[string]Distribution{}, holds: map[string]string{}}
}

func (r *Registry) Record(distribution Distribution) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.latest[distribution.OperationID] = distribution
}

func (r *Registry) Hold(operationID, reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.holds[operationID] = reason
}

func (r *Registry) Release(operationID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.holds, operationID)
}

func (r *Registry) Verify(operation model.Operation) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if reason := r.holds[operation.ID]; reason != "" {
		return errors.New(reason)
	}
	distribution, ok := r.latest[operation.ID]
	if !ok || distribution.Generation != operation.Generation {
		return errors.New("support distribution is missing")
	}
	return nil
}

func (r *Registry) Held(operationID string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	reason, ok := r.holds[operationID]
	return reason, ok
}

func (r *Registry) Snapshot(operationID string) (Distribution, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	distribution, ok := r.latest[operationID]
	return distribution, ok
}

func (r *Registry) Holds() map[string]string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]string, len(r.holds))
	for operationID, reason := range r.holds {
		result[operationID] = reason
	}
	return result
}
