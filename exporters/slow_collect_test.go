package exporters

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-kit/log"
	"github.com/jarcoal/httpmock"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

// slowTestExporter returns an exporter named "neutron" with a "port" metric
// whose collector counts its calls and sends two metrics.
func slowTestExporter(calls *int, fail *bool) (*BaseOpenStackExporter, *PrometheusMetric) {
	desc := prometheus.NewDesc("openstack_neutron_port", "port", []string{"uuid"}, nil)
	metric := &PrometheusMetric{
		Metric: desc,
		Fn: func(_ *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
			*calls++
			if *fail {
				return errors.New("neutron down")
			}
			ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1, "p1")
			ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1, "p2")
			return nil
		},
	}
	return &BaseOpenStackExporter{Name: "neutron", ExporterConfig: ExporterConfig{Prefix: "openstack"}}, metric
}

// collectOnce runs RunCollection and returns how many metrics it sent.
func collectOnce(t *testing.T, e *BaseOpenStackExporter, m *PrometheusMetric, name string) (int, error) {
	ch := make(chan prometheus.Metric, 100)
	err := e.RunCollection(m, name, ch, log.NewNopLogger())
	close(ch)
	n := 0
	for range ch {
		n++
	}
	return n, err
}

func withSlowCollect(t *testing.T, interval time.Duration, start time.Time) *time.Time {
	t.Helper()
	resetSlowCollect()
	SlowCollectInterval = interval
	now := start
	nowFunc = func() time.Time { return now }
	t.Cleanup(func() {
		SlowCollectInterval = 0
		nowFunc = time.Now
		resetSlowCollect()
	})
	return &now
}

func TestSlowCollectRunsOnlyWhenDue(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	now := withSlowCollect(t, 20*time.Minute, t0)

	calls, fail := 0, false
	e, m := slowTestExporter(&calls, &fail)

	// First sweep collects.
	n, err := collectOnce(t, e, m, "port")
	assert.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.Equal(t, 1, calls)

	// Sweeps every 5 minutes reuse the last metrics without calling OpenStack.
	for _, d := range []time.Duration{5 * time.Minute, 10 * time.Minute, 15 * time.Minute} {
		*now = t0.Add(d)
		n, err = collectOnce(t, e, m, "port")
		assert.NoError(t, err)
		assert.Equal(t, 2, n, "metrics must stay in the output between runs")
		assert.Equal(t, 1, calls, "no OpenStack call before the interval has passed")
	}

	// A little under the interval still runs (slack for sweep jitter).
	*now = t0.Add(20*time.Minute - 5*time.Second)
	n, err = collectOnce(t, e, m, "port")
	assert.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.Equal(t, 2, calls)

	// The interval is counted from that run, not from the first one.
	*now = t0.Add(25 * time.Minute)
	_, _ = collectOnce(t, e, m, "port")
	assert.Equal(t, 2, calls)
}

func TestSlowCollectOffByDefault(t *testing.T) {
	resetSlowCollect()
	t.Cleanup(resetSlowCollect)
	SlowCollectInterval = 0

	calls, fail := 0, false
	e, m := slowTestExporter(&calls, &fail)
	for i := 0; i < 3; i++ {
		_, err := collectOnce(t, e, m, "port")
		assert.NoError(t, err)
	}
	assert.Equal(t, 3, calls, "every sweep collects when the flag is not set")
}

func TestSlowCollectOnlyAffectsListedCollectors(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	withSlowCollect(t, 20*time.Minute, t0)

	calls, fail := 0, false
	e, m := slowTestExporter(&calls, &fail)
	e.Name = "neutron"
	for i := 0; i < 3; i++ {
		_, err := collectOnce(t, e, m, "routers") // neutron-routers is not slow
		assert.NoError(t, err)
	}
	assert.Equal(t, 3, calls)
}

func TestSlowCollectFailedRunIsRetriedNextSweep(t *testing.T) {
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	now := withSlowCollect(t, 20*time.Minute, t0)

	calls, fail := 0, true
	e, m := slowTestExporter(&calls, &fail)

	_, err := collectOnce(t, e, m, "port")
	assert.Error(t, err)
	assert.Equal(t, 1, calls)

	// Not remembered as a success, so the next sweep tries again at once.
	*now = t0.Add(5 * time.Minute)
	fail = false
	n, err := collectOnce(t, e, m, "port")
	assert.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.Equal(t, 2, calls)
}

// TestNovaSlowCollectReusesTotalVms gathers the nova exporter twice, like two
// sweeps, and checks that the servers are only listed once while total_vms and
// server_status are in both results.
func (suite *NovaTestSuite) TestNovaSlowCollectReusesTotalVms() {
	t := suite.T()
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	now := withSlowCollect(t, 20*time.Minute, t0)

	// The mock fixtures answer each URL only twice, so both sweeps reuse the
	// suite's exporter. The slow-collect state is package-level, so this
	// behaves like two sweeps with fresh exporter objects.
	gather := func() map[string]int {
		registry := prometheus.NewPedanticRegistry()
		registry.MustRegister(*suite.Exporter)
		families, err := registry.Gather()
		assert.NoError(t, err)
		out := map[string]int{}
		for _, f := range families {
			out[f.GetName()] = len(f.GetMetric())
		}
		return out
	}

	first := gather()
	assert.Equal(t, 1, first["openstack_nova_total_vms"])
	assert.Equal(t, 1, first["openstack_nova_server_status"])

	*now = t0.Add(5 * time.Minute)
	second := gather()
	assert.Equal(t, 1, second["openstack_nova_total_vms"], "total_vms must still be exported")
	assert.Equal(t, 1, second["openstack_nova_server_status"], "server_status must still be exported")
	assert.Equal(t, 1, second["openstack_nova_running_vms"], "normal metrics are still collected")

	info := httpmock.GetCallCountInfo()
	listed := 0
	for k, v := range info {
		if strings.HasPrefix(k, "GET") && strings.Contains(k, "/compute/servers/detail") {
			listed += v
		}
	}
	assert.Equal(t, 1, listed, "servers listed once for two sweeps")
}
