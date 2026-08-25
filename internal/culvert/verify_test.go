package culvert

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentDockFlowsKeepCulvertDirectionExclusive(t *testing.T) {
	manager := NewManager(time.Minute)
	start := make(chan struct{})
	var successes atomic.Int64
	var wait sync.WaitGroup
	for index := 0; index < 64; index++ {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			<-start
			direction := "flood"
			if index%2 == 0 { direction = "drain" }
			if _, err := manager.Acquire(string(rune('a'+index)), int64(index+1), direction, time.Now().UTC()); err == nil {
				successes.Add(1)
			}
		}(index)
	}
	close(start)
	wait.Wait()
	if successes.Load() != 1 {
		t.Fatalf("culvert granted %d concurrent owners", successes.Load())
	}
}
