package model

import "time"

type EquipmentState string

const (
	Idle     EquipmentState = "idle"
	Starting EquipmentState = "starting"
	Running  EquipmentState = "running"
	Stopping EquipmentState = "stopping"
	Faulted  EquipmentState = "faulted"
)

type Equipment struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	State     EquipmentState `json:"state"`
	Direction string         `json:"direction,omitempty"`
	Epoch     int64          `json:"epoch"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func NewEquipment(id, kind string) Equipment {
	return Equipment{ID: id, Kind: kind, State: Idle, UpdatedAt: time.Now().UTC()}
}

func (e Equipment) Transition(state EquipmentState, direction string, epoch int64, now time.Time) Equipment {
	e.State = state
	e.Direction = direction
	e.Epoch = epoch
	e.UpdatedAt = now
	return e
}
