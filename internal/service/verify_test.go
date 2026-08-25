package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"drydock/internal/culvert"
	"drydock/internal/journal"
	"drydock/internal/model"
	"drydock/internal/permit"
)

type barrierLog struct { mu sync.Mutex; values []string }
func (l *barrierLog) add(value string) { l.mu.Lock(); l.values = append(l.values, value); l.mu.Unlock() }
func (l *barrierLog) index(value string) int { l.mu.Lock(); defer l.mu.Unlock(); for index,item := range l.values { if item==value { return index } }; return -1 }
type barrierDock struct{ log *barrierLog }
func (f barrierDock) Load(journal.Replayed) { f.log.add("dock") }
type barrierFlow struct{ log *barrierLog }
func (f barrierFlow) Restore(culvert.Lease) { f.log.add("flow") }
type barrierSupport struct{ log *barrierLog }
func (f barrierSupport) Hold(string,string) { f.log.add("support") }
func (f barrierSupport) Release(string) { f.log.add("support") }
type barrierPump struct{ log *barrierLog }
func (f barrierPump) Resume(_ context.Context, _ model.Operation, held bool) error { f.log.add("pump"); if held { return errors.New("support hold") }; return nil }
type barrierPermit struct{ log *barrierLog }
func (f barrierPermit) Restore(model.Operation, []permit.Permit) { f.log.add("permit") }
func (f barrierPermit) Safe(model.Operation) bool { return true }

func TestRecoveryLoadsSupportStateBeforeFloodControls(t *testing.T) {
	log := &barrierLog{}
	coordinator := NewCoordinator(barrierDock{log}, barrierFlow{log}, barrierSupport{log}, barrierPump{log}, barrierPermit{log})
	operation := model.NewOperation("operation", "MV Meridian", time.Now().UTC()).Advance(model.Refloating, time.Now().UTC())
	plan := RecoveryPlan{Replayed: journal.Replayed{Operations: map[string]model.Operation{operation.ID: operation}}, Lease: culvert.Lease{ID: "lease", OperationID: operation.ID, Generation: operation.Generation, Direction: "flood"}, Operation: operation, SupportHold: true, SupportReason: "load hold"}
	if err := coordinator.Recover(context.Background(), plan); err == nil { t.Fatal("support hold should block pump recovery") }
	if log.index("support") < 0 || log.index("pump") < 0 || log.index("support") > log.index("pump") { t.Fatalf("support barrier loaded too late: %v", log.values) }
}
