package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type Metrics struct {
	TotalQueries   atomic.Int64
	BlockedQueries atomic.Int64
	CacheHits      atomic.Int64
	UpstreamErrors atomic.Int64
	upstreamRTTns  atomic.Int64
	upstreamRTTcnt atomic.Int64
}

func New() *Metrics {
	return &Metrics{}
}

func (m *Metrics) IncrTotal() {
	m.TotalQueries.Add(1)
}

func (m *Metrics) IncrBlocked() {
	m.BlockedQueries.Add(1)
}

func (m *Metrics) IncrCacheHit() {
	m.CacheHits.Add(1)
}

func (m *Metrics) IncrUpstreamError() {
	m.UpstreamErrors.Add(1)
}

func (m *Metrics) ObserveUpstreamRTT(d time.Duration) {
	m.upstreamRTTns.Add(d.Nanoseconds())
	m.upstreamRTTcnt.Add(1)
}

func (m *Metrics) avgUpstreamRTTms() float64 {
	cnt := m.upstreamRTTcnt.Load()
	if cnt == 0 {
		return 0
	}
	return float64(m.upstreamRTTns.Load()) / float64(cnt) / 1e6
}

// Handler returns an HTTP handler that serves Prometheus-format text metrics.
func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# HELP fluffy_queries_total Total DNS queries received\n")
		fmt.Fprintf(w, "# TYPE fluffy_queries_total counter\n")
		fmt.Fprintf(w, "fluffy_queries_total %d\n", m.TotalQueries.Load())

		fmt.Fprintf(w, "# HELP fluffy_blocked_total Total DNS queries blocked\n")
		fmt.Fprintf(w, "# TYPE fluffy_blocked_total counter\n")
		fmt.Fprintf(w, "fluffy_blocked_total %d\n", m.BlockedQueries.Load())

		fmt.Fprintf(w, "# HELP fluffy_cache_hits_total Total DNS cache hits\n")
		fmt.Fprintf(w, "# TYPE fluffy_cache_hits_total counter\n")
		fmt.Fprintf(w, "fluffy_cache_hits_total %d\n", m.CacheHits.Load())

		fmt.Fprintf(w, "# HELP fluffy_upstream_errors_total Total upstream DNS errors\n")
		fmt.Fprintf(w, "# TYPE fluffy_upstream_errors_total counter\n")
		fmt.Fprintf(w, "fluffy_upstream_errors_total %d\n", m.UpstreamErrors.Load())

		fmt.Fprintf(w, "# HELP fluffy_upstream_rtt_avg_ms Average upstream DNS RTT in ms\n")
		fmt.Fprintf(w, "# TYPE fluffy_upstream_rtt_avg_ms gauge\n")
		fmt.Fprintf(w, "fluffy_upstream_rtt_avg_ms %.2f\n", m.avgUpstreamRTTms())
	})
}
