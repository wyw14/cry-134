package caisson

import (
	"testing"
	"time"
)

func TestCaissonRetryRequiresCurrentLatchProof(t *testing.T) {
	state := NewState()
	epoch1 := state.Begin("command-1")
	old := Proof{OperationID: "operation", Generation: 1, CommandID: "command-1", Epoch: epoch1, LatchClosed: true, SealPressure: 2.5, LeakRate: 0.05, RecordedAt: time.Now().UTC()}
	if !state.Accept(old) {
		t.Fatal("first command proof was rejected")
	}
	state.Begin("command-2")
	if state.Accept(old) {
		t.Fatal("retry accepted acknowledgement from prior command")
	}
	proof, _ := state.Current()
	if proof.CommandID != "" {
		t.Fatalf("stale proof became current: %+v", proof)
	}
}
