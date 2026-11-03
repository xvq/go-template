// Package serverstatus collects lightweight, per-server runtime statistics.
package serverstatus

import (
	"runtime"
	"runtime/metrics"
	"sync/atomic"
	"time"
)

type Collector struct {
	appName, version, commit string
	startedAt                time.Time
	total                    atomic.Uint64
	active                   atomic.Int64
}

type Snapshot struct {
	AppName        string    `json:"app_name"`
	Version        string    `json:"version"`
	Commit         string    `json:"commit"`
	StartedAt      time.Time `json:"started_at"`
	UptimeSeconds  int64     `json:"uptime_seconds"`
	RequestsTotal  uint64    `json:"requests_total"`
	RequestsActive int64     `json:"requests_active"`
	Goroutines     int       `json:"goroutines"`
	MemoryBytes    uint64    `json:"memory_bytes"`
}

func New(appName, version, commit string) *Collector {
	return &Collector{appName: appName, version: version, commit: commit, startedAt: time.Now()}
}

func (c *Collector) RequestStarted() {
	c.total.Add(1)
	c.active.Add(1)
}

func (c *Collector) RequestFinished() { c.active.Add(-1) }

// Snapshot reads live runtime metrics without forcing GC or querying the OS.
// Counters are individually atomic, not a transactionally consistent snapshot.
func (c *Collector) Snapshot() Snapshot {
	samples := []metrics.Sample{
		{Name: "/memory/classes/total:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
	}
	metrics.Read(samples)
	return Snapshot{
		AppName: c.appName, Version: c.version, Commit: c.commit,
		StartedAt: c.startedAt.UTC(), UptimeSeconds: int64(time.Since(c.startedAt).Seconds()),
		RequestsTotal: c.total.Load(), RequestsActive: c.active.Load(),
		Goroutines:  runtime.NumGoroutine(),
		MemoryBytes: samples[0].Value.Uint64() - samples[1].Value.Uint64(),
	}
}
