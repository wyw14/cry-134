package model

import "time"

type Evidence struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Kind        string    `json:"kind"`
	SourceID    string    `json:"source_id"`
	Revision    string    `json:"revision"`
	Value       float64   `json:"value"`
	RecordedAt  time.Time `json:"recorded_at"`
}

type Incident struct {
	ID          string    `json:"id"`
	OperationID string    `json:"operation_id"`
	Severity    string    `json:"severity"`
	Message     string    `json:"message"`
	RecordedAt  time.Time `json:"recorded_at"`
}

type Interlock struct {
	Name      string    `json:"name"`
	Allowed   bool      `json:"allowed"`
	Reason    string    `json:"reason"`
	CheckedAt time.Time `json:"checked_at"`
}

func NewInterlock(name string, allowed bool, reason string, now time.Time) Interlock {
	return Interlock{Name: name, Allowed: allowed, Reason: reason, CheckedAt: now}
}
