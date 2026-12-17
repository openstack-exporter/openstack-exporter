package exporters

import (
	"fmt"
	"sync"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/prometheus/client_golang/prometheus"
)

// SlowCollectInterval is how often the collectors listed in
// slowCollectedMetrics really query OpenStack. It is set from
// --slow-collect-interval. 0 disables the feature: every collector runs on
// every sweep.
var SlowCollectInterval time.Duration

// slowCollectedMetrics are the collectors that list every port or every
// server of the region. They are the expensive ones, so they can be run less
// often than the rest. The key has the same format as --disable-metric:
// "<exporter>-<metric>".
var slowCollectedMetrics = map[string]bool{
	"neutron-port":   true,
	"nova-total_vms": true,
}

// slowCollectSlack lets a collector run when it is only a little short of the
// interval. Sweeps start a fixed period apart but the collector starts a bit
// after its sweep does, so without it a 20m interval could end up running
// every 25m.
const slowCollectSlack = 15 * time.Second

// nowFunc is replaced in tests.
var nowFunc = time.Now

// slowCollectEntry is the last result of one slow collector.
type slowCollectEntry struct {
	mu      sync.Mutex
	valid   bool
	lastRun time.Time
	metrics []prometheus.Metric
}

// Exporter objects are created again for every sweep, so the last results
// have to live outside them.
var (
	slowCollectMu      sync.Mutex
	slowCollectEntries = map[string]*slowCollectEntry{}
)

func resetSlowCollect() {
	slowCollectMu.Lock()
	defer slowCollectMu.Unlock()
	slowCollectEntries = map[string]*slowCollectEntry{}
}

func isSlowCollected(exporterName, metricName string) bool {
	return slowCollectedMetrics[fmt.Sprintf("%s-%s", exporterName, metricName)]
}

func slowCollectEntryFor(exporter *BaseOpenStackExporter, metricName string) *slowCollectEntry {
	endpoint := ""
	if exporter.Client != nil {
		endpoint = exporter.Client.ServiceURL()
	}
	key := fmt.Sprintf("%s|%s-%s", endpoint, exporter.Name, metricName)

	slowCollectMu.Lock()
	defer slowCollectMu.Unlock()
	e, ok := slowCollectEntries[key]
	if !ok {
		e = &slowCollectEntry{}
		slowCollectEntries[key] = e
	}
	return e
}

// metricRecorder passes metrics through to out and keeps a copy of them.
type metricRecorder struct {
	ch      chan prometheus.Metric
	done    chan struct{}
	metrics []prometheus.Metric
}

func newMetricRecorder(out chan<- prometheus.Metric) *metricRecorder {
	r := &metricRecorder{ch: make(chan prometheus.Metric), done: make(chan struct{})}
	go func() {
		defer close(r.done)
		for m := range r.ch {
			r.metrics = append(r.metrics, m)
			out <- m
		}
	}()
	return r
}

// finish waits until every metric sent to r.ch has been passed on.
func (r *metricRecorder) finish() {
	close(r.ch)
	<-r.done
}

// runSlowCollection runs the collector only when SlowCollectInterval has
// passed since its last successful run. In between it sends the metrics of
// that run again, so they stay in the output of every sweep.
//
// A failed run is not remembered, so the next sweep tries again.
func (exporter *BaseOpenStackExporter) runSlowCollection(metric *PrometheusMetric, metricName string, ch chan<- prometheus.Metric, logger log.Logger) error {
	entry := slowCollectEntryFor(exporter, metricName)
	entry.mu.Lock()
	defer entry.mu.Unlock()

	now := nowFunc()
	if entry.valid {
		age := now.Sub(entry.lastRun)
		if age+slowCollectSlack < SlowCollectInterval {
			level.Info(logger).Log("msg", "Slow collector not due, reusing its last metrics", "exporter", exporter.GetName(),
				"metrics", metricName, "age", age.Round(time.Second), "interval", SlowCollectInterval)
			for _, m := range entry.metrics {
				ch <- m
			}
			return nil
		}
	}

	rec := newMetricRecorder(ch)
	err := exporter.runCollection(metric, metricName, rec.ch, logger)
	rec.finish()
	if err != nil {
		return err
	}

	entry.metrics = rec.metrics
	entry.lastRun = now
	entry.valid = true
	return nil
}
