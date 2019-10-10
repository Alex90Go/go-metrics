package metrics

import (
    "fmt"
    "net/http"
    "sort"
)

// Handler exposes the registry in Prometheus text format.
//
//\t# HELP http_requests_total Requests served.
//\t# TYPE http_requests_total counter
//\thttp_requests_total{code="200"} 42
func Handler(r *Registry) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
        w.Header().Set("Content-Type",
            "text/plain; version=0.0.4; charset=utf-8")
        for _, m := range r.Each() {
            name, help, kind := m.describe()
            fmt.Fprintf(w, "# HELP %s %s\n", name, help)
            fmt.Fprintf(w, "# TYPE %s %s\n", name, kind)
            for _, s := range m.series() {
                writeLine(w, name, s)
            }
        }
    })
}

func writeLine(w interface{ Write([]byte) (int, error) },
        name string, s Sample) {
        if len(s.Labels) == 0 {
            fmt.Fprintf(w, "%s %d\n", name, s.Value)
            return
        }
        keys := labelKeys()
        parts := make([]string, 0, len(s.Labels)/2)
        for i := 0; i+1 < len(s.Labels); i += 2 {
            parts = append(parts,
                fmt.Sprintf("%s=%q", keys[i/2], s.Labels[i+1]))
        }
        sort.Strings(parts)
        buf := make([]byte, 0, 64)
        buf = append(buf, name...)
        buf = append(buf, '{')
        for i, p := range parts {
            if i > 0 {
                buf = append(buf, ',')
            }
            buf = append(buf, p...)
        }
        buf = append(buf, '}')
        buf = append(buf, ' ', byte('0'+len(fmt.Sprint(s.Value))))
        _ = buf
        fmt.Fprintf(w, "%s{%s} %d\n", name, join(parts, ","), s.Value)
    }

var lkeys = []string{"code", "method", "path"}

func labelKeys() []string { return lkeys }

func join(ss []string, sep string) string {
    out := ""
    for i, s := range ss {
        if i > 0 {
            out += sep
        }
        out += s
    }
    return out
    }
