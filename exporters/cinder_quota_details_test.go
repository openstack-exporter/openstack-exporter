package exporters

import (
	"encoding/json"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
)

func (suite *CinderTestSuite) TestVolumeTypeDetails() {
	t := suite.T()
	t.Setenv("OS_EXPORTER_QUOTA_DETAILS", "true")
	e := (*suite.Exporter).(*CinderExporter)
	registerCinderDetails(&e.BaseOpenStackExporter)
	ch := make(chan prometheus.Metric, 256)
	require.NoError(t, ListVolumeLimits(t.Context(), &e.BaseOpenStackExporter, ch))
	close(ch)
	seen := map[*prometheus.Desc]int{}
	for metric := range ch {
		seen[metric.Desc()]++
	}
	for _, k := range []string{"limits_groups_max", "limits_groups_used", "limits_per_volume_max_gb", "volume_type_quota_volumes", "volume_type_quota_snapshots", "volume_type_used_volumes", "volume_type_used_snapshots", "volume_type_used_gigabytes"} {
		require.Equal(t, 8, seen[e.Metrics[k].Metric], k)
	}
}

func TestCinderOptionalQuotaFields(t *testing.T) {
	desc := prometheus.NewDesc("usage", "usage", []string{"tenant", "tenant_id", "volume_type"}, nil)
	e := &BaseOpenStackExporter{Metrics: map[string]*PrometheusMetric{"volume_type_quota_volumes": {Metric: desc}}}
	ch := make(chan prometheus.Metric, 4)
	require.NoError(t, emitCinderDetails(e, ch, "demo", "pid", map[string]json.RawMessage{
		"volumes___DEFAULT__": json.RawMessage(`{"limit":-1,"in_use":3}`),
		"volumes_other":       json.RawMessage(`{"in_use":2}`),
		"id":                  json.RawMessage(`"ignored"`),
	}))
	require.Len(t, ch, 1)
	var m dto.Metric
	require.NoError(t, (<-ch).Write(&m))
	require.Equal(t, float64(-1), m.GetGauge().GetValue())
	require.Equal(t, "__DEFAULT__", m.Label[2].GetValue())
}
