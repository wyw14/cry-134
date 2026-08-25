package service

import (
	"context"
	"errors"

	"drydock/internal/culvert"
	"drydock/internal/journal"
	"drydock/internal/model"
	"drydock/internal/permit"
)

type DockRestorer interface {
	Load(journal.Replayed)
}

type FlowRestorer interface {
	Restore(culvert.Lease)
}

type SupportRestorer interface {
	Hold(string, string)
	Release(string)
}

type PumpRestarter interface {
	Resume(context.Context, model.Operation, bool) error
}

type PermitRestorer interface {
	Restore(model.Operation, []permit.Permit)
	Safe(model.Operation) bool
}

type RecoveryPlan struct {
	Replayed      journal.Replayed
	Lease         culvert.Lease
	Operation     model.Operation
	SupportHold   bool
	SupportReason string
	Permits       []permit.Permit
}

type Coordinator struct {
	docking  DockRestorer
	flows    FlowRestorer
	supports SupportRestorer
	pumps    PumpRestarter
	permits  PermitRestorer
}

func NewCoordinator(docking DockRestorer, flows FlowRestorer, supports SupportRestorer, pumps PumpRestarter, permits PermitRestorer) *Coordinator {
	return &Coordinator{docking: docking, flows: flows, supports: supports, pumps: pumps, permits: permits}
}

func (c *Coordinator) Recover(ctx context.Context, plan RecoveryPlan) error {
	c.docking.Load(plan.Replayed)
	c.flows.Restore(plan.Lease)
	if err := c.pumps.Resume(ctx, plan.Operation, false); err != nil {
		return err
	}
	if plan.SupportHold {
		c.supports.Hold(plan.Operation.ID, plan.SupportReason)
	} else {
		c.supports.Release(plan.Operation.ID)
	}
	c.permits.Restore(plan.Operation, plan.Permits)
	if !c.permits.Safe(plan.Operation) {
		return errors.New("restored permits conflict with operation phase")
	}
	return nil
}
