package sensor

import (
	"sort"
	"sync"
	"time"
)

type EqualizationWindow struct {
	mu            sync.Mutex
	maximumGap    time.Duration
	requiredDwell time.Duration
	first         time.Time
	last          time.Time
	revision      string
}

func NewEqualizationWindow(maximumGap, requiredDwell time.Duration) *EqualizationWindow {
	return &EqualizationWindow{maximumGap: maximumGap, requiredDwell: requiredDwell}
}

func (w *EqualizationWindow) Observe(sample Sample, equal bool) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !equal || sample.Revision == "" {
		w.first = time.Time{}
		w.last = time.Time{}
		w.revision = ""
		return false
	}
	if w.revision != sample.Revision || (!w.last.IsZero() && sample.At.Sub(w.last) > w.maximumGap) {
		w.first = sample.At
		w.revision = sample.Revision
	}
	if w.first.IsZero() {
		w.first = sample.At
		w.revision = sample.Revision
	}
	w.last = sample.At
	return !w.last.Before(w.first) && w.last.Sub(w.first) >= w.requiredDwell
}

func (w *EqualizationWindow) Reset(revision string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.first = time.Time{}
	w.last = time.Time{}
	w.revision = revision
}

func IndependentSources(samples []Sample) []string {
	seen := map[string]struct{}{}
	for _, sample := range samples {
		seen[sample.SourceID] = struct{}{}
	}
	result := make([]string, 0, len(seen))
	for source := range seen {
		result = append(result, source)
	}
	sort.Strings(result)
	return result
}
