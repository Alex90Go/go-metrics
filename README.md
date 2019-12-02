go-metrics
==========

Small Prometheus-friendly metrics for Go services:
counter, gauge, registry, text exposition. No
dependencies, ~400 lines, made for polaris services.

Use
---

    var reqs = metrics.NewCounter(
        "http_requests_total", "Requests served.")

    // handler:
    reqs.Inc()

    // scrape endpoint:
    mux.Handle("/metrics", metrics.Handler(metrics.Default()))

Format is the Prometheus text format (0.0.4); scrape
with any Prometheus instance.
