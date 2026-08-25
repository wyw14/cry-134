package sensor

import (
	"testing"
	"time"
)

func TestLevelEqualizationBreaksOnTelemetryGap(t *testing.T) {
	window := NewEqualizationWindow(time.Second, 2*time.Second)
	start := time.Unix(100, 0).UTC()
	if window.Observe(Sample{SensorID: "level", SourceID: "depth", Revision: "r1", At: start}, true) {
		t.Fatal("window completed on first sample")
	}
	if window.Observe(Sample{SensorID: "level", SourceID: "depth", Revision: "r1", At: start.Add(500 * time.Millisecond)}, true) {
		t.Fatal("window completed before dwell")
	}
	if window.Observe(Sample{SensorID: "level", SourceID: "depth", Revision: "r1", At: start.Add(3 * time.Second)}, true) {
		t.Fatal("telemetry gap counted toward continuous dwell")
	}
}
