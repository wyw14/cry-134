package support

import (
	"errors"
	"testing"
)

func TestDockingResultPreservesKeelBlockTimeout(t *testing.T) {
	timeout := errors.New("keel block confirmation timed out")
	coordinator := &Coordinator{}
	err := coordinator.CompleteChecks(timeout, nil)
	if !errors.Is(err, timeout) {
		t.Fatalf("load timeout was lost after mooring success: %v", err)
	}
}
