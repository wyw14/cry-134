package support

import (
	"sync"
	"time"
)

type Window struct {
	mu         sync.Mutex
	required   time.Duration
	maximumGap time.Duration
	started    time.Time
	last       time.Time
	revision   string
}

func NewWindow(required, maximumGap time.Duration) *Window {
	return &Window{required: required, maximumGap: maximumGap}
}

func (w *Window) Observe(distribution Distribution, balanced bool) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := distribution.ConfirmedAt
	if !balanced || distribution.Revision == "" {
		w.started = time.Time{}
		w.last = time.Time{}
		w.revision = ""
		return false
	}
	if w.revision != distribution.Revision || (!w.last.IsZero() && now.Sub(w.last) > w.maximumGap) {
		w.started = now
		w.revision = distribution.Revision
	}
	if w.started.IsZero() {
		w.started = now
		w.revision = distribution.Revision
	}
	w.last = now
	return now.Sub(w.started) >= w.required
}

func (w *Window) Reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.started = time.Time{}
	w.last = time.Time{}
	w.revision = ""
}
