package serverstatus

import (
	"sync"
	"testing"
	"time"
)

func TestConcurrentRequestsAndSnapshot(t *testing.T) {
	before := time.Now()
	c := New("app", "v1", "abc")
	var started, done sync.WaitGroup
	const count = 64
	started.Add(count)
	done.Add(count)
	release := make(chan struct{})
	for i := 0; i < count; i++ {
		go func() {
			defer done.Done()
			c.RequestStarted()
			started.Done()
			<-release
			c.RequestFinished()
		}()
	}
	started.Wait()
	snapshot := c.Snapshot()
	close(release)
	done.Wait()
	if snapshot.RequestsTotal != count || snapshot.RequestsActive != count {
		t.Fatalf("in-flight counters: %+v", snapshot)
	}
	if snapshot.AppName != "app" || snapshot.Version != "v1" || snapshot.Commit != "abc" {
		t.Fatalf("metadata: %+v", snapshot)
	}
	if snapshot.StartedAt.Before(before) || snapshot.StartedAt.Location() != time.UTC || snapshot.UptimeSeconds < 0 || snapshot.Goroutines < 1 || snapshot.MemoryBytes == 0 {
		t.Fatalf("runtime snapshot: %+v", snapshot)
	}
	final := c.Snapshot()
	if final.RequestsActive != 0 || final.RequestsTotal != count {
		t.Fatalf("final counters: %+v", final)
	}
	if New("other", "", "").Snapshot().RequestsTotal != 0 {
		t.Fatal("collectors share counters")
	}
}
