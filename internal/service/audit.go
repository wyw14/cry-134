package service

import (
	"fmt"
	"time"

	"drydock/internal/model"
)

type AuditCheck struct {
	Name        string `json:"name"`
	OperationID string `json:"operation_id,omitempty"`
	Passed      bool   `json:"passed"`
	Detail      string `json:"detail"`
}

type AuditReport struct {
	CapturedAt time.Time    `json:"captured_at"`
	Consistent bool         `json:"consistent"`
	Checks     []AuditCheck `json:"checks"`
}

type AuditSummary struct {
	Consistent       bool `json:"consistent"`
	CheckCount       int  `json:"check_count"`
	FailureCount     int  `json:"failure_count"`
	RunningEquipment int  `json:"running_equipment"`
}

func (r *Runtime) AuditSummary() AuditSummary {
	report := r.Audit()
	failures := 0
	for _, check := range report.Checks {
		if !check.Passed {
			failures++
		}
	}
	running := 0
	for _, equipment := range r.equipment.All() {
		if equipment.State == model.Running || equipment.State == model.Starting {
			running++
		}
	}
	return AuditSummary{Consistent: report.Consistent, CheckCount: len(report.Checks), FailureCount: failures, RunningEquipment: running}
}

func (r *Runtime) Audit() AuditReport {
	report := AuditReport{CapturedAt: time.Now().UTC(), Consistent: true, Checks: []AuditCheck{}}
	operations := r.dockingState.All()
	seen := map[string]struct{}{}
	for _, operation := range operations {
		_, duplicate := seen[operation.ID]
		seen[operation.ID] = struct{}{}
		report.add("operation identity", operation.ID, operation.ID != "" && !duplicate, "operation IDs must be present and unique")
		report.add("operation generation", operation.ID, operation.Generation > 0, fmt.Sprintf("generation=%d", operation.Generation))
		report.add("operation phase", operation.ID, validPhase(operation.Phase), string(operation.Phase))
		if operation.Phase == model.Supported {
			report.add("supported proof", operation.ID, operation.SupportedProof != "", "supported state requires a durable load proof")
			if err := r.supportRegistry.Verify(operation); err != nil {
				report.add("support registry", operation.ID, false, err.Error())
			} else {
				report.add("support registry", operation.ID, true, "same-generation distribution is present")
			}
		}
		if operation.Phase == model.Complete {
			report.add("dry proof", operation.ID, operation.DryProof != "", "complete state requires a durable caisson proof")
			report.add("caisson seal", operation.ID, r.CaissonSealed(operation.ID), "current caisson proof must remain sealed")
		}
		for _, kind := range []string{"dewatering", "support"} {
			value, ok := r.permitState.Get(operation.ID, kind)
			if !ok || !value.Granted {
				continue
			}
			err := r.VerifyInterlock(operation.ID, kind)
			report.add("permit "+kind, operation.ID, err == nil, detail(err, "permit is bound to the current operation generation"))
		}
	}
	if lease, ok := r.culvertCoordinator.Active(); ok {
		operation, exists := r.dockingState.Get(lease.OperationID)
		valid := exists && operation.Generation == lease.Generation && (lease.Direction == "flood" || lease.Direction == "drain")
		report.add("culvert owner", lease.OperationID, valid, fmt.Sprintf("direction=%s fence=%d", lease.Direction, lease.Fence))
	} else {
		report.add("culvert owner", "", true, "flow path is idle")
	}
	for _, unit := range r.pumpState.All() {
		if !unit.Running {
			continue
		}
		operation, exists := r.dockingState.Get(unit.OperationID)
		valid := exists && operation.Generation == unit.Generation && operation.Phase != model.Suspended
		report.add("pump generation", unit.OperationID, valid, fmt.Sprintf("unit=%s stage=%d direction=%s", unit.ID, unit.Stage, unit.Direction))
	}
	for _, equipment := range r.equipment.All() {
		report.add("equipment state", "", validEquipmentState(equipment.State), fmt.Sprintf("equipment=%s state=%s", equipment.ID, equipment.State))
	}
	report.add("atomic snapshot", "", r.snapshots.Exists() || len(operations) == 0, "active operations require an atomic runtime snapshot")
	for _, check := range report.Checks {
		if !check.Passed {
			report.Consistent = false
			break
		}
	}
	return report
}

func validEquipmentState(state model.EquipmentState) bool {
	switch state {
	case model.Idle, model.Starting, model.Running, model.Stopping, model.Faulted:
		return true
	default:
		return false
	}
}

func (r *AuditReport) add(name, operationID string, passed bool, value string) {
	r.Checks = append(r.Checks, AuditCheck{Name: name, OperationID: operationID, Passed: passed, Detail: value})
}

func validPhase(phase model.Phase) bool {
	switch phase {
	case model.Preparing, model.Flooding, model.Positioning, model.Dewatering, model.Supported, model.Suspended, model.Refloating, model.Complete:
		return true
	default:
		return false
	}
}

func detail(err error, success string) string {
	if err != nil {
		return err.Error()
	}
	return success
}
