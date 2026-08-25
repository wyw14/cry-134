package vessel

import (
	"testing"
	"time"

	"drydock/internal/sensor"
)

func TestSupportPermitRequiresIndependentDraftSources(t *testing.T) {
	now := time.Now().UTC()
	samples := []sensor.Sample{{SensorID: "pressure-raw", SourceID: "pressure-port", Kind: "pressure", Revision: "r1", Value: 5.0, At: now}, {SensorID: "draft-derived", SourceID: "pressure-port", Kind: "draft", Revision: "r1", Value: 5.0, At: now}}
	_, err := NewCalculator(NewState()).Calculate("operation", 1, samples)
	if err == nil {
		t.Fatal("one physical source was counted as independent evidence")
	}
}
