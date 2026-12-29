package exporters

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

func registerCinderDetails(e *BaseOpenStackExporter) {
	if os.Getenv("OS_EXPORTER_QUOTA_DETAILS") != "true" || e.DisableSlowMetrics {
		return
	}
	for _, name := range []string{"limits_groups_max", "limits_groups_used", "limits_per_volume_max_gb"} {
		e.AddMetric(name, nil, []string{"tenant", "tenant_id"}, "", nil)
	}
	for _, name := range []string{"volume_type_quota_volumes", "volume_type_quota_snapshots", "volume_type_used_volumes", "volume_type_used_snapshots", "volume_type_used_gigabytes"} {
		e.AddMetric(name, nil, []string{"tenant", "tenant_id", "volume_type"}, "", nil)
	}
}

// Decode dynamic resource names from the existing usage response. The typed
// QuotaUsageSet drops per-type fields and cannot distinguish missing from zero.
func emitCinderDetails(e *BaseOpenStackExporter, ch chan<- prometheus.Metric, tenant, id string, fields map[string]json.RawMessage) error {
	emit := func(name string, n *int, labels ...string) {
		if m := e.Metrics[name]; m != nil && n != nil {
			ch <- prometheus.MustNewConstMetric(m.Metric, prometheus.GaugeValue, float64(*n), labels...)
		}
	}
	for key, raw := range fields {
		resource, kind, typed := strings.Cut(key, "_")
		if key != "groups" && key != "per_volume_gigabytes" && !(typed && kind != "" && (resource == "volumes" || resource == "snapshots" || resource == "gigabytes")) {
			continue
		}
		var q struct {
			Limit *int `json:"limit"`
			InUse *int `json:"in_use"`
		}
		if err := json.Unmarshal(raw, &q); err != nil {
			return fmt.Errorf("Cinder quota %s: %w", key, err)
		}
		switch key {
		case "groups":
			emit("limits_groups_max", q.Limit, tenant, id)
			emit("limits_groups_used", q.InUse, tenant, id)
		case "per_volume_gigabytes":
			emit("limits_per_volume_max_gb", q.Limit, tenant, id)
		default:
			if resource != "gigabytes" {
				emit("volume_type_quota_"+resource, q.Limit, tenant, id, kind)
			}
			emit("volume_type_used_"+resource, q.InUse, tenant, id, kind)
		}
	}
	return nil
}
