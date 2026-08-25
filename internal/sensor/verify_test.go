package sensor

import (
	"testing"
	"time"
)

func TestSurveyDatumRevisionInvalidatesAttitudeWindow(t *testing.T) {
	state := NewState()
	state.Put(Sample{SensorID: "fore", SourceID: "laser", Kind: "attitude", Revision: "datum-1", Value: 0.1, At: time.Now().UTC()})
	state.ResetKind("attitude", "datum-2")
	if samples := state.ByKind("attitude"); len(samples) != 0 {
		t.Fatalf("old datum samples survived reset: %v", samples)
	}
	window := NewEqualizationWindow(3*time.Second, 2*time.Second)
	start := time.Unix(200, 0).UTC()
	window.Observe(Sample{SensorID: "fore", SourceID: "laser", Revision: "datum-1", At: start}, true)
	if !window.Observe(Sample{SensorID: "fore", SourceID: "laser", Revision: "datum-1", At: start.Add(2*time.Second)}, true) {
		t.Fatal("first revision never completed its window")
	}
	if window.Observe(Sample{SensorID: "fore", SourceID: "laser", Revision: "datum-2", At: start.Add(2100*time.Millisecond)}, true) {
		t.Fatal("new datum reused the prior attitude window")
	}
}
