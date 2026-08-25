package sensor

import (
	"testing"
	"time"
)

// sample stamps a level Sample at the given time for a single sensor source.
func sample(at time.Time, revision string) Sample {
	return Sample{SensorID: "dock-level", SourceID: "gauge", Kind: "level", Revision: revision, Value: 8.5, At: at}
}

// feed walks a continuous stream of equal samples from start for the given
// span, stepping by step (which must be <= maximumGap so the window treats the
// stream as continuous). It returns whether the final sample satisfied dwell.
func feed(w *EqualizationWindow, start time.Time, step, span time.Duration, revision string) bool {
	var complete bool
	for elapsed := time.Duration(0); elapsed <= span; elapsed += step {
		complete = w.Observe(sample(start.Add(elapsed), revision), true)
	}
	return complete
}

func TestEqualizationWindow_CompletesOnContinuousSamples(t *testing.T) {
	t0 := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	w := NewEqualizationWindow(30*time.Second, 2*time.Minute)

	// A continuous stream (step <= maximumGap) spanning the required dwell
	// must satisfy the proof. One tick short of the boundary must not.
	if feed(w, t0, 30*time.Second, 2*time.Minute-time.Second, "rev-1") {
		t.Fatal("expected dwell to be incomplete one tick before the boundary")
	}
	if !feed(w, t0, 30*time.Second, 2*time.Minute, "rev-1") {
		t.Fatal("expected dwell to complete after a continuous window spanning the required dwell")
	}
}

func TestEqualizationWindow_RequiresFreshDwellAfterGapEvenWithSameRevision(t *testing.T) {
	t0 := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	w := NewEqualizationWindow(30*time.Second, 2*time.Minute)

	// Build ~90s of continuous proof so the window is partway to satisfying dwell.
	if feed(w, t0, 30*time.Second, 90*time.Second, "rev-1") {
		t.Fatal("expected dwell to be incomplete partway through")
	}

	// Gauge goes dark for three minutes: no samples arrive, so the next sample
	// is separated from the previous one by far more than maximumGap. Even
	// though the resumed value carries the same revision and is still "equal",
	// the sampling gap must reset the continuous proof and forbid opening the
	// dock gate immediately.
	resume := t0.Add(90*time.Second + 3*time.Minute)
	if w.Observe(sample(resume, "rev-1"), true) {
		t.Fatal("must not satisfy dwell immediately after a sampling gap; continuous proof must reset")
	}

	// The prior 90s must not contribute: dwell restarts from the resumed
	// sample, so a fresh continuous stream is required for the full dwell again.
	// One tick short of the fresh dwell must still be incomplete.
	if feed(w, resume, 30*time.Second, 2*time.Minute-time.Second, "rev-1") {
		t.Fatal("expected dwell to remain incomplete until a fresh full continuous window accumulates")
	}
	// Crossing the fresh dwell boundary finally completes.
	if !feed(w, resume, 30*time.Second, 2*time.Minute, "rev-1") {
		t.Fatal("expected dwell to complete after a fresh continuous window following the gap")
	}
}

func TestEqualizationWindow_GapAtMaximumBoundaryIsContinuous(t *testing.T) {
	t0 := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	// A gap of exactly maximumGap is tolerated (not strictly greater), so the
	// stream remains continuous and dwell still accumulates.
	w := NewEqualizationWindow(30*time.Second, 1*time.Minute)

	if feed(w, t0, 30*time.Second, 1*time.Minute-time.Second, "rev-1") {
		t.Fatal("expected dwell incomplete one tick before the boundary")
	}
	if !feed(w, t0, 30*time.Second, 1*time.Minute, "rev-1") {
		t.Fatal("expected dwell to complete at exactly the required continuous dwell")
	}
}

func TestEqualizationWindow_UnequalSampleResets(t *testing.T) {
	t0 := time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC)
	w := NewEqualizationWindow(30*time.Second, 1*time.Minute)

	if w.Observe(sample(t0, "rev-1"), true) {
		t.Fatal("expected dwell incomplete at start")
	}
	// An unequal sample tears down the proof entirely.
	if w.Observe(sample(t0.Add(15*time.Second), "rev-1"), false) {
		t.Fatal("unequal sample must not satisfy dwell")
	}
	// Resuming an equal sample restarts from scratch.
	if w.Observe(sample(t0.Add(16*time.Second), "rev-1"), true) {
		t.Fatal("expected dwell to be incomplete immediately after a reset")
	}
}
