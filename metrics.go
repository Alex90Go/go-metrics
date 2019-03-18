package metrics

import (
    "sort"
    "sync"
)

// Metric is anything the registry can expose.
type Metric interface {
    describe() (name, help, kind string)
    series() []Sample
}

// Sample is one labelled value.
type Sample struct {
    Labels []string
    Value  uint64
}

// Registry holds all metrics.
type Registry struct {
    mu       sync.RWMutex
    metrics  []Metric
}

var def = NewRegistry()

// Default returns the process-wide registry.
func Default() *Registry { return def }

// NewRegistry creates an isolated registry (tests).
func NewRegistry() *Registry { return &Registry{} }

// Register adds a metric (panic on duplicate name).
func (r *Registry) Register(m Metric) {
    name, _, _ := m.describe()
    r.mu.Lock()
    defer r.mu.Unlock()
    for _, x := range r.metrics {
        n, _, _ := x.describe()
        if n == name {
            panic("metrics: duplicate " + name)
        }
    }
    r.metrics = append(r.metrics, m)
}

// Each returns all metrics sorted by name.
func (r *Registry) Each() []Metric {
    r.mu.RLock()
    defer r.mu.RUnlock()
    out := make([]Metric, len(r.metrics))
    copy(out, r.metrics)
    sort.Slice(out, func(i, j int) bool {
        a, _, _ := out[i].describe()
        b, _, _ := out[j].describe()
        return a < b
    })
    return out
    }
