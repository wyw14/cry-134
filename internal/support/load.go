package support

import (
	"errors"
	"math"
	"time"
)

type Load struct {
	BlockID     string    `json:"block_id"`
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Kilonewtons float64   `json:"kilonewtons"`
	Revision    string    `json:"revision"`
	ObservedAt  time.Time `json:"observed_at"`
}

type Distribution struct {
	OperationID string    `json:"operation_id"`
	Generation  int64     `json:"generation"`
	Revision    string    `json:"revision"`
	Loads       []Load    `json:"loads"`
	Total       float64   `json:"total"`
	Spread      float64   `json:"spread"`
	ConfirmedAt time.Time `json:"confirmed_at"`
}

func BuildDistribution(operationID string, generation int64, loads []Load) (Distribution, error) {
	if len(loads) < 3 {
		return Distribution{}, errors.New("at least three keel block loads are required")
	}
	revision := loads[0].Revision
	minimum := loads[0].Kilonewtons
	maximum := loads[0].Kilonewtons
	total := 0.0
	for _, load := range loads {
		if load.OperationID != operationID || load.Generation != generation || load.Revision != revision {
			return Distribution{}, errors.New("load evidence generation or revision mismatch")
		}
		if math.IsNaN(load.Kilonewtons) || load.Kilonewtons <= 0 {
			return Distribution{}, errors.New("invalid keel block load")
		}
		total += load.Kilonewtons
		minimum = math.Min(minimum, load.Kilonewtons)
		maximum = math.Max(maximum, load.Kilonewtons)
	}
	return Distribution{OperationID: operationID, Generation: generation, Revision: revision, Loads: append([]Load(nil), loads...), Total: total, Spread: maximum - minimum, ConfirmedAt: time.Now().UTC()}, nil
}

func (d Distribution) Balanced(maximumSpread float64) bool {
	return len(d.Loads) >= 3 && d.Total > 0 && d.Spread <= maximumSpread
}
