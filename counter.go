// Package metrics — small Prometheus-style metric registry.
//
// Design notes (2019): no dependencies, text exposition
// format compatible with Prometheus scrapes. Labels are
// a fixed key set per metric family.
package metrics

import (
    "sort"
    "sync"
    "sync/atomic"
)

// Counter is a monotonically increasing 64-bit counter.
type Counter struct {
    name   string
    help   string
    labels []string
    m      sync.Map // label tuple -> *uint64
}

// NewCounter registers a counter in the default registry.
func NewCounter(name, help string, labels ...string) *Counter {
    c := &Counter{name: name, help: help, labels: labels}
    Default().Register(c)
    return c
}

// Inc adds 1 for the given label values (positional).
func (c *Counter) Inc(vals ...string) {
    c.Add(1, vals...)
}

// Add adds v for the given label values.
func (c *Counter) Add(v uint64, vals ...string) {
    k := key(vals)
    p, _ := c.m.LoadOrStore(k, new(uint64))
    atomic.AddUint64(p.(*uint64), v)
}

// describe implements Metric.
func (c *Counter) describe() (name, help, kind string) {
    return c.name, c.help, "counter"
}

// series implements Metric.
func (c *Counter) series() []Sample {
    var out []Sample
    c.m.Range(func(k, v interface{}) bool {
        out = append(out, Sample{
            Labels: decodeKey(k.(string)),
            Value:  atomic.LoadUint64(v.(*uint64)),
        })
        return true
    })
    sort.Slice(out, func(i, j int) bool {
        return out[i].Labels[0] < out[j].Labels[0]
    })
    return out
}

func key(vals []string) string {
    s := ""
    for _, v := range vals {
        s += v + "\x00"
    }
    return s
}
