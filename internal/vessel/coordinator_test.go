package vessel

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// recordingDriver captures the sequence of valve operations and the flow it reports.
type recordingDriver struct {
	calls    []string // ordered log of "close:src", "flow:src", "open:tgt", ...
	flow     float64
	openFail map[string]bool
}

func (d *recordingDriver) Close(_ context.Context, tank string) error {
	d.calls = append(d.calls, "close:"+tank)
	return nil
}

func (d *recordingDriver) Open(_ context.Context, tank string) error {
	d.calls = append(d.calls, "open:"+tank)
	if d.openFail[tank] {
		return errors.New("open failed")
	}
	return nil
}

func (d *recordingDriver) Flow(_ context.Context, tank string) (float64, error) {
	d.calls = append(d.calls, "flow:"+tank)
	return d.flow, nil
}

// TestTransferIsolatesSourceBeforeTargetOpen guards the regression fixed in this change:
// the target branch must not be energized until the source path is isolated and its flow
// has returned to zero. Reordering these steps causes reverse ballast motion and attitude
// oscillation during leveling swaps.
func TestTransferIsolatesSourceBeforeTargetOpen(t *testing.T) {
	driver := &recordingDriver{flow: 0}
	coord := NewCoordinator(NewState(), driver)

	if err := coord.Transfer(context.Background(), "ballast-fore", "ballast-aft"); err != nil {
		t.Fatalf("transfer: %v", err)
	}

	want := []string{"close:ballast-fore", "flow:ballast-fore", "open:ballast-aft"}
	if len(driver.calls) != len(want) {
		t.Fatalf("call sequence = %v, want %v", driver.calls, want)
	}
	for i, c := range driver.calls {
		if c != want[i] {
			t.Fatalf("step %d = %q, want %q (full sequence %v)", i, c, want[i], driver.calls)
		}
	}

	final := coord.state.Ballast()
	if final.SourceOpen {
		t.Fatalf("source valve should be closed after transfer, got SourceOpen=true")
	}
	if !final.TargetOpen {
		t.Fatalf("target valve should be open after transfer, got TargetOpen=false")
	}
}

// TestTransferRefusesResidualSourceFlow ensures the target stays closed when the source
// flow has not returned to zero after isolation.
func TestTransferRefusesResidualSourceFlow(t *testing.T) {
	driver := &recordingDriver{flow: 0.05} // residual flow past isolation
	coord := NewCoordinator(NewState(), driver)

	err := coord.Transfer(context.Background(), "ballast-fore", "ballast-aft")
	if err == nil || !strings.Contains(err.Error(), "flow has not stopped") {
		t.Fatalf("expected residual-flow error, got %v", err)
	}

	// No target open call should have been issued.
	for _, c := range driver.calls {
		if strings.HasPrefix(c, "open:") {
			t.Fatalf("target energized despite residual source flow; sequence %v", driver.calls)
		}
	}

	final := coord.state.Ballast()
	if final.TargetOpen {
		t.Fatalf("target must remain closed when source flow has not stopped")
	}
}
