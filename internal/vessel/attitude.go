package vessel

import (
	"errors"
	"math"
	"sort"
	"time"

	"drydock/internal/sensor"
)

type Calculator struct {
	state *State
}

func NewCalculator(state *State) *Calculator {
	return &Calculator{state: state}
}

func (c *Calculator) Calculate(operationID string, generation int64, samples []sensor.Sample) (Attitude, error) {
	if len(samples) < 2 {
		return Attitude{}, errors.New("at least two measurements are required")
	}
	revision := samples[0].Revision
	for _, sample := range samples {
		if sample.Revision != revision {
			return Attitude{}, errors.New("mixed survey revisions")
		}
	}
	sourceSet := map[string]struct{}{}
	for _, sample := range samples {
		sourceSet[sample.SensorID] = struct{}{}
	}
	sources := make([]string, 0, len(sourceSet))
	for source := range sourceSet {
		sources = append(sources, source)
	}
	sort.Strings(sources)
	if len(sources) < 2 {
		return Attitude{}, errors.New("independent measurement sources are required")
	}
	sorted := append([]sensor.Sample(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].SensorID < sorted[j].SensorID })
	sum := 0.0
	for _, sample := range sorted {
		sum += sample.Value
	}
	mean := sum / float64(len(sorted))
	attitude := Attitude{OperationID: operationID, Generation: generation, Revision: revision, Trim: sorted[len(sorted)-1].Value - sorted[0].Value, Heel: math.Abs(sorted[0].Value - mean), MeanDraft: mean, IndependentSources: sources, ObservedAt: time.Now().UTC()}
	c.state.SetAttitude(attitude)
	return attitude, nil
}

func (c *Calculator) Level(maxTrim, maxHeel float64) bool {
	value := c.state.Attitude()
	return math.Abs(value.Trim) <= maxTrim && math.Abs(value.Heel) <= maxHeel && len(value.IndependentSources) >= 2
}
