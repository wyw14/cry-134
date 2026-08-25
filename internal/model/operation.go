package model

import "time"

type Phase string

const (
	Preparing   Phase = "preparing"
	Flooding    Phase = "flooding"
	Positioning Phase = "positioning"
	Dewatering  Phase = "dewatering"
	Supported   Phase = "supported"
	Suspended   Phase = "suspended"
	Refloating  Phase = "refloating"
	Complete    Phase = "complete"
)

type Operation struct {
	ID             string    `json:"id"`
	Vessel         string    `json:"vessel"`
	Generation     int64     `json:"generation"`
	Phase          Phase     `json:"phase"`
	StartedAt      time.Time `json:"started_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Alarm          string    `json:"alarm,omitempty"`
	SupportedProof string    `json:"supported_proof,omitempty"`
	DryProof       string    `json:"dry_proof,omitempty"`
}

func NewOperation(id, vessel string, now time.Time) Operation {
	return Operation{ID: id, Vessel: vessel, Generation: now.UnixNano(), Phase: Preparing, StartedAt: now, UpdatedAt: now}
}

func (o Operation) Advance(phase Phase, now time.Time) Operation {
	o.Phase = phase
	o.UpdatedAt = now
	return o
}

func (o Operation) WithAlarm(alarm string, now time.Time) Operation {
	o.Alarm = alarm
	o.UpdatedAt = now
	return o
}
