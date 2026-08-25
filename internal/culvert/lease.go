package culvert

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Lease struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Direction   string    `json:"direction"`
	Fence       int64     `json:"fence"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type Manager struct {
	mu        sync.Mutex
	active    Lease
	nextFence int64
	ttl       time.Duration
}

func NewManager(ttl time.Duration) *Manager {
	return &Manager{ttl: ttl}
}

func (m *Manager) Acquire(operationID string, generation int64, direction string, now time.Time) (Lease, error) {
	if direction != "flood" && direction != "drain" {
		return Lease{}, errors.New("invalid culvert direction")
	}
	m.mu.Lock()
	if m.active.ID != "" && now.Before(m.active.ExpiresAt) {
		if m.active.OperationID == operationID && m.active.Generation == generation && m.active.Direction == direction {
			m.active.ExpiresAt = now.Add(m.ttl)
			m.mu.Unlock()
			return m.active, nil
		}
		m.mu.Unlock()
		return Lease{}, errors.New("culvert is owned by another flow")
	}
	m.mu.Unlock()
	time.Sleep(time.Millisecond)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextFence++
	m.active = Lease{ID: uuid.NewString(), OperationID: operationID, Generation: generation, Direction: direction, Fence: m.nextFence, ExpiresAt: now.Add(m.ttl)}
	return m.active, nil
}

func (m *Manager) Release(lease Lease) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if lease.ID != m.active.ID || lease.Fence != m.active.Fence {
		return false
	}
	m.active = Lease{}
	return true
}

func (m *Manager) Active(now time.Time) (Lease, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active.ID == "" || !now.Before(m.active.ExpiresAt) {
		m.active = Lease{}
		return Lease{}, false
	}
	return m.active, true
}

func (m *Manager) Restore(lease Lease) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.active = lease
	if lease.Fence > m.nextFence {
		m.nextFence = lease.Fence
	}
}
