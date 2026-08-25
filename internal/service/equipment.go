package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"drydock/internal/model"
	"drydock/internal/pump"
)

type equipmentRegistry struct {
	mu     sync.RWMutex
	values map[string]model.Equipment
}

func newEquipmentRegistry(ids ...string) *equipmentRegistry {
	values := map[string]model.Equipment{}
	for _, id := range ids {
		values[id] = model.NewEquipment(id, equipmentKind(id))
	}
	return &equipmentRegistry{values: values}
}

func equipmentKind(id string) string {
	switch id {
	case "caisson":
		return "gate"
	case "culvert":
		return "flow-path"
	case "pump-a", "pump-b":
		return "pump"
	default:
		return "ballast-valve"
	}
}

func (r *equipmentRegistry) transition(id string, state model.EquipmentState, direction string, epoch int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.values[id]
	if !ok {
		return errors.New("equipment not found")
	}
	r.values[id] = value.Transition(state, direction, epoch, time.Now().UTC())
	return nil
}

func (r *equipmentRegistry) All() []model.Equipment {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Equipment, 0, len(r.values))
	for _, value := range r.values {
		result = append(result, value)
	}
	return result
}

type caissonDriver struct{ equipment *equipmentRegistry }

func (d *caissonDriver) Lock(ctx context.Context, command string, epoch int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.equipment.transition("caisson", model.Running, "lock:"+command, epoch)
}

func (d *caissonDriver) Unlock(ctx context.Context, command string, epoch int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.equipment.transition("caisson", model.Idle, "unlock:"+command, epoch)
}

type culvertDriver struct{ equipment *equipmentRegistry }

func (d *culvertDriver) SetDirection(ctx context.Context, direction string, fence int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.equipment.transition("culvert", model.Running, direction, fence)
}

func (d *culvertDriver) Close(ctx context.Context, fence int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.equipment.transition("culvert", model.Idle, "", fence)
}

type pumpDriver struct{ equipment *equipmentRegistry }

func (d *pumpDriver) Start(ctx context.Context, unit pump.Unit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return d.equipment.transition(unit.ID, model.Running, unit.Direction, unit.Generation)
}

func (d *pumpDriver) Stop(ctx context.Context, unit pump.Unit) error {
	if err := ctx.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return d.equipment.transition(unit.ID, model.Idle, "", unit.Generation)
}

type ballastDriver struct {
	equipment *equipmentRegistry
	mu        sync.Mutex
	flow      map[string]float64
}

func (d *ballastDriver) ensure() {
	if d.flow == nil {
		d.flow = map[string]float64{}
	}
}

func (d *ballastDriver) Close(ctx context.Context, tank string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ensure()
	d.flow[tank] = 0
	return d.equipment.transition(tank, model.Idle, "closed", 0)
}

func (d *ballastDriver) Open(ctx context.Context, tank string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ensure()
	d.flow[tank] = 1
	return d.equipment.transition(tank, model.Running, "open", 0)
}

func (d *ballastDriver) Flow(ctx context.Context, tank string) (float64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ensure()
	return d.flow[tank], nil
}
