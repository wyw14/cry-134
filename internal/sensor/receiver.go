package sensor

import (
	"errors"
	"math"
	"time"
)

type Receiver struct {
	state  *State
	maxAge time.Duration
}

func NewReceiver(state *State, maxAge time.Duration) *Receiver {
	return &Receiver{state: state, maxAge: maxAge}
}

func (r *Receiver) Accept(sample Sample) error {
	if sample.SensorID == "" || sample.SourceID == "" || sample.Kind == "" || sample.Revision == "" {
		return errors.New("incomplete sensor identity")
	}
	if sample.At.IsZero() {
		return errors.New("sample time is required")
	}
	if math.IsNaN(sample.Value) || math.IsInf(sample.Value, 0) {
		return errors.New("sample value is not finite")
	}
	if time.Since(sample.At) > r.maxAge {
		return errors.New("sample is stale")
	}
	currentRevision := r.state.Revision(sample.Kind)
	if currentRevision != "" && currentRevision != sample.Revision {
		r.state.ResetKind(sample.Kind, sample.Revision)
	}
	r.state.Put(sample)
	return nil
}

func (r *Receiver) State() *State {
	return r.state
}
