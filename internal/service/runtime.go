package service

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"drydock/internal/caisson"
	"drydock/internal/culvert"
	"drydock/internal/dock"
	"drydock/internal/docking"
	"drydock/internal/emergency"
	"drydock/internal/journal"
	"drydock/internal/model"
	"drydock/internal/permit"
	"drydock/internal/pump"
	"drydock/internal/sensor"
	"drydock/internal/support"
	"drydock/internal/vessel"
)

type Runtime struct {
	log                *journal.Store
	snapshots          *journal.SnapshotStore
	writer             *journal.EvidenceWriter
	equipment          *equipmentRegistry
	dockingState       *docking.State
	docking            *docking.Coordinator
	waterState         *dock.State
	basin              *dock.Basin
	caissonController  *caisson.Controller
	caissonCoordinator *caisson.Coordinator
	culvertCoordinator *culvert.Coordinator
	pumpState          *pump.State
	sensorState        *sensor.State
	sensorReceiver     *sensor.Receiver
	levelWindow        *sensor.EqualizationWindow
	attitude           *vessel.Calculator
	vesselGuard        *vessel.Guard
	ballast            *vessel.Coordinator
	supportRegistry    *support.Registry
	supportCoordinator *support.Coordinator
	permitState        *permit.State
	permitEvaluator    *permit.Evaluator
	permitInterlocks   *permit.Interlocks
	permitRecovery     *permit.Recovery
	refloat            *emergency.Refloat
	recovery           *Recovery
	incidentMu         sync.RWMutex
	incidents          []model.Incident
}

func NewRuntime(dataDir string) *Runtime {
	log := journal.NewStore(filepath.Join(dataDir, "events.jsonl"))
	snapshots := journal.NewSnapshotStore(filepath.Join(dataDir, "runtime-snapshot.json"))
	writer := journal.NewEvidenceWriter(log)
	equipment := newEquipmentRegistry("caisson", "culvert", "pump-a", "pump-b", "ballast-fore", "ballast-aft")
	sensorState := sensor.NewState()
	sensorReceiver := sensor.NewReceiver(sensorState, 10*time.Minute)
	levelWindow := sensor.NewEqualizationWindow(30*time.Second, 2*time.Minute)
	vesselState := vessel.NewState()
	attitude := vessel.NewCalculator(vesselState)
	ballast := vessel.NewCoordinator(vesselState, &ballastDriver{equipment: equipment})
	vesselGuard := vessel.NewGuard(vesselState)
	supportRegistry := support.NewRegistry()
	supportEvaluator := support.NewEvaluator(vesselGuard, 100, 0.25, 0.2)
	supportCoordinator := support.NewCoordinator(supportEvaluator, support.NewWindow(0, 30*time.Second), writer)
	caissonState := caisson.NewState()
	caissonController := caisson.NewController(caissonState, &caissonDriver{equipment: equipment})
	caissonCoordinator := caisson.NewCoordinator(caissonState, writer)
	waterState := dock.NewState()
	basin := dock.NewBasin(waterState, -1, 20)
	waterView := dock.NewOperationView(waterState)
	culvertCoordinator := culvert.NewCoordinator(culvert.NewManager(30*time.Second), &culvertDriver{equipment: equipment})
	pumpState := pump.NewState("pump-a", "pump-b")
	pumpWorker := pump.NewWorker(pumpState, &pumpDriver{equipment: equipment}, 20*time.Millisecond)
	pumpCoordinator := pump.NewCoordinator(pumpState, pumpWorker, culvertCoordinator)
	pumpDispatcher := pump.NewDispatcher(pumpCoordinator)
	pumpRecovery := pump.NewRecovery(pumpDispatcher, pumpState)
	refloat := emergency.NewRefloat(pumpDispatcher, "pump-a", "pump-b")
	permitState := permit.NewState()
	permitEvaluator := permit.NewEvaluator(permitState, caisson.NewPermitView(caissonState), waterView, supportRegistry, vesselGuard)
	permitRecovery := permit.NewRecovery(permitState)
	dockingState := docking.NewState()
	dockingCoordinator := docking.NewCoordinator(dockingState, log, caissonCoordinator, permitEvaluator, pumpDispatcher)
	dockingRecovery := docking.NewRecovery(dockingState)
	recoveryCoordinator := NewCoordinator(dockingRecovery, culvertCoordinator, supportRegistry, pumpRecovery, permitRecovery)
	return &Runtime{log: log, snapshots: snapshots, writer: writer, equipment: equipment, dockingState: dockingState, docking: dockingCoordinator, waterState: waterState, basin: basin, caissonController: caissonController, caissonCoordinator: caissonCoordinator, culvertCoordinator: culvertCoordinator, pumpState: pumpState, sensorState: sensorState, sensorReceiver: sensorReceiver, levelWindow: levelWindow, attitude: attitude, vesselGuard: vesselGuard, ballast: ballast, supportRegistry: supportRegistry, supportCoordinator: supportCoordinator, permitState: permitState, permitEvaluator: permitEvaluator, permitInterlocks: permit.NewInterlocks(permitState), permitRecovery: permitRecovery, refloat: refloat, recovery: NewRecovery(log, recoveryCoordinator), incidents: []model.Incident{}}
}

func (r *Runtime) Restore(ctx context.Context) error {
	if err := r.recovery.Restore(ctx); err != nil {
		return err
	}
	records, err := r.log.Records()
	if err != nil {
		return err
	}
	replayed, err := journal.Replay(records)
	if err != nil {
		return err
	}
	r.incidentMu.Lock()
	r.incidents = append([]model.Incident(nil), replayed.Incidents...)
	r.incidentMu.Unlock()
	return nil
}

func (r *Runtime) CreateOperation(vesselName string) (model.Operation, error) {
	operation, err := r.docking.Create(vesselName)
	if err != nil {
		return operation, err
	}
	if err := r.seedEvidence(operation); err != nil {
		return operation, err
	}
	return operation, r.Checkpoint()
}

func (r *Runtime) seedEvidence(operation model.Operation) error {
	revision := "survey-" + operation.ID
	now := time.Now().UTC()
	fore := sensor.Sample{SensorID: "draft-fore", SourceID: "fore-pressure", Kind: "draft", Revision: revision, Value: 5.0, At: now}
	aft := sensor.Sample{SensorID: "draft-aft", SourceID: "aft-laser", Kind: "draft", Revision: revision, Value: 5.05, At: now}
	if err := r.sensorReceiver.Accept(fore); err != nil {
		return err
	}
	if err := r.sensorReceiver.Accept(aft); err != nil {
		return err
	}
	if _, err := r.attitude.Calculate(operation.ID, operation.Generation, []sensor.Sample{fore, aft}); err != nil {
		return err
	}
	loads := []support.Load{{BlockID: "fore", OperationID: operation.ID, Generation: operation.Generation, Kilonewtons: 900, Revision: revision, ObservedAt: now}, {BlockID: "mid", OperationID: operation.ID, Generation: operation.Generation, Kilonewtons: 940, Revision: revision, ObservedAt: now}, {BlockID: "aft", OperationID: operation.ID, Generation: operation.Generation, Kilonewtons: 910, Revision: revision, ObservedAt: now}}
	distribution, err := support.BuildDistribution(operation.ID, operation.Generation, loads)
	if err != nil {
		return err
	}
	r.supportRegistry.Record(distribution)
	if err := r.basin.Observe(operation, 8.5, now); err != nil {
		return err
	}
	_, err = r.basin.PlanTarget(operation, 0.2)
	return err
}

func (r *Runtime) SealCaisson(ctx context.Context, operation model.Operation) error {
	command, epoch, err := r.caissonController.Lock(ctx)
	if err != nil {
		return err
	}
	if err := r.caissonController.Acknowledge(operation.ID, operation.Generation, command, epoch, 2.5, 0.05); err != nil {
		return err
	}
	_, err = r.caissonCoordinator.CommitSeal(operation)
	return err
}

func (r *Runtime) BeginDewatering(ctx context.Context, operationID string) (model.Operation, error) {
	operation, ok := r.dockingState.Get(operationID)
	if !ok {
		return model.Operation{}, errors.New("operation not found")
	}
	if err := r.SealCaisson(ctx, operation); err != nil {
		return operation, err
	}
	updated, err := r.docking.BeginDewatering(ctx, operation, []string{"pump-a", "pump-b"})
	if err != nil {
		return updated, err
	}
	return updated, r.Checkpoint()
}

func (r *Runtime) Suspend(ctx context.Context, operationID, reason string) (model.Operation, error) {
	if current, ok := r.dockingState.Get(operationID); ok && current.Phase == model.Refloating {
		if err := r.refloat.Stop(ctx, current); err != nil {
			return current, err
		}
	}
	operation, err := r.docking.Suspend(ctx, operationID, reason)
	if err != nil {
		return operation, err
	}
	r.permitRecovery.Clear(operationID, reason)
	r.supportRegistry.Hold(operationID, reason)
	incident, writeErr := r.writer.Incident(operationID, "critical", reason)
	if writeErr != nil {
		return operation, writeErr
	}
	r.incidentMu.Lock()
	r.incidents = append(r.incidents, incident)
	r.incidentMu.Unlock()
	return operation, r.Checkpoint()
}

func (r *Runtime) TransferBallast(ctx context.Context, source, target string) error {
	return r.ballast.Transfer(ctx, source, target)
}

func (r *Runtime) StopBallast(ctx context.Context) error {
	return r.ballast.Stop(ctx)
}

func (r *Runtime) ObserveLevel(operationID string, sample sensor.Sample, equal bool) (bool, error) {
	operation, ok := r.dockingState.Get(operationID)
	if !ok {
		return false, errors.New("operation not found")
	}
	if err := r.sensorReceiver.Accept(sample); err != nil {
		return false, err
	}
	if err := r.basin.Observe(operation, sample.Value, sample.At); err != nil {
		return false, err
	}
	return r.levelWindow.Observe(sample, equal), nil
}

func (r *Runtime) LatestSensor(id string) (sensor.Sample, bool) {
	return r.sensorState.Latest(id)
}

func (r *Runtime) BeginRefloat(ctx context.Context, operationID string) (model.Operation, error) {
	operation, ok := r.dockingState.Get(operationID)
	if !ok {
		return model.Operation{}, errors.New("operation not found")
	}
	_, held := r.supportRegistry.Held(operationID)
	operation, err := r.refloat.Start(ctx, operation, held)
	if err != nil {
		return operation, err
	}
	r.dockingState.Put(operation)
	return operation, r.Checkpoint()
}

func (r *Runtime) CommitSupport(operationID string) (model.Operation, error) {
	operation, ok := r.dockingState.Get(operationID)
	if !ok {
		return model.Operation{}, errors.New("operation not found")
	}
	distribution, ok := r.supportRegistry.Snapshot(operationID)
	if !ok {
		return operation, errors.New("support distribution not found")
	}
	updated, supportErr := r.supportCoordinator.Commit(operation, distribution)
	result := docking.MergeResult(updated, r.supportCoordinator.CompleteChecks(supportErr, nil), nil)
	if err := result.Error(); err != nil {
		return result.Operation, err
	}
	r.supportRegistry.Record(distribution)
	r.dockingState.Put(result.Operation)
	if _, err := r.permitEvaluator.GrantSupport(result.Operation); err != nil {
		return result.Operation, err
	}
	return result.Operation, r.Checkpoint()
}

func (r *Runtime) RecalibrateDatum(revision string) sensor.Snapshot {
	before := sensor.Capture(r.sensorState, "draft")
	sensor.Rebase(r.sensorState, "draft", revision)
	r.supportCoordinator.Reset()
	return before
}

func (r *Runtime) Attitude() vessel.Attitude {
	return r.vesselGuard.Snapshot()
}

func (r *Runtime) WaterHistory() []dock.WaterState {
	return r.waterState.History()
}

func (r *Runtime) WaterAtTarget() bool {
	return r.basin.AtTarget(0.05)
}

func (r *Runtime) ActiveFlow() (culvert.Lease, bool) {
	return r.culvertCoordinator.Active()
}

func (r *Runtime) CompleteDewatering(operationID string) (model.Operation, error) {
	operation, ok := r.dockingState.Get(operationID)
	if !ok {
		return model.Operation{}, errors.New("operation not found")
	}
	updated, err := r.caissonCoordinator.CompleteDewatering(operation)
	if err != nil {
		return operation, err
	}
	r.dockingState.Put(updated)
	return updated, r.Checkpoint()
}

func (r *Runtime) ReleaseCaisson(ctx context.Context) error {
	return r.caissonController.Unlock(ctx)
}

func (r *Runtime) CaissonSealed(operationID string) bool {
	operation, ok := r.dockingState.Get(operationID)
	return ok && r.caissonCoordinator.Sealed(operation)
}

func (r *Runtime) VerifyInterlock(operationID, kind string) error {
	operation, ok := r.dockingState.Get(operationID)
	if !ok {
		return errors.New("operation not found")
	}
	if err := r.permitEvaluator.Require(operation, kind); err != nil {
		return err
	}
	return r.permitInterlocks.Check(operation, kind)
}

func (r *Runtime) Water() dock.WaterState {
	return r.waterState.Current()
}

func (r *Runtime) Pumps() []pump.Unit {
	return r.pumpState.All()
}

func (r *Runtime) Sensors() []sensor.Sample {
	return r.sensorState.ByKind("draft")
}
