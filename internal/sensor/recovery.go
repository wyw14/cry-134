package sensor

import "time"

type Snapshot struct {
	Samples    []Sample  `json:"samples"`
	CapturedAt time.Time `json:"captured_at"`
}

func Capture(state *State, kinds ...string) Snapshot {
	all := []Sample{}
	for _, kind := range kinds {
		all = append(all, state.ByKind(kind)...)
	}
	return Snapshot{Samples: all, CapturedAt: time.Now().UTC()}
}

func Restore(snapshot Snapshot, state *State, receiver *Receiver) []error {
	errorsFound := []error{}
	for _, sample := range snapshot.Samples {
		if err := receiver.Accept(sample); err != nil {
			errorsFound = append(errorsFound, err)
		}
	}
	return errorsFound
}

func Rebase(state *State, kind, revision string) {
	state.ResetKind(kind, revision)
}
