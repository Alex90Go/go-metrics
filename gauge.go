package metrics

import "sync/atomic"

// Gauge is a value that can go up and down.
// Stored as uint64; callers encode signed values by
// offsetting with MaxUint64 (kept simple in v1).
type Gauge struct {
    name string
    help string
    v    uint64
}

// NewGauge registers a gauge in the default registry.
func NewGauge(name, help string) *Gauge {
    g := &Gauge{name: name, help: help}
    Default().Register(g)
    return g
}

// Set sets the value.
func (g *Gauge) Set(v uint64) {
    atomic.StoreUint64(&g.v, v)
}

// Inc/Dec for convenience.
func (g *Gauge) Inc() { atomic.AddUint64(&g.v, 1) }
func (g *Gauge) Dec() { atomic.AddUint64(&g.v, ^uint64(0)) }

func (g *Gauge) describe() (string, string, string) {
    return g.name, g.help, "gauge"
}

func (g *Gauge) series() []Sample {
    return []Sample{{Labels: nil, Value: atomic.LoadUint64(&g.v)}}
}
