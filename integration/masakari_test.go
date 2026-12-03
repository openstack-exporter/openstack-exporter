package integration

import (
	"log"
	"testing"

	"github.com/alecthomas/kingpin/v2"
	"github.com/openstack-exporter/openstack-exporter/integration/clients"
)

func TestMasakariIntegration(t *testing.T) {
	clients.RequireLong(t)

	// Apply CLI defaults when starting the exporter directly in this test.
	if _, err := kingpin.CommandLine.Parse(nil); err != nil {
		t.Fatalf("Failed to initialize exporter flags: %v", err)
	}

	failWithBody := func(t *testing.T, body string, msg string, args ...interface{}) {
		t.Helper()
		log.Printf("Metrics body:\n%s\n", body)
		t.Fatalf(msg, args...)
	}

	_, cleanup, err := startOpenStackExporter([]string{"instance-ha"})
	if err != nil {
		t.Fatalf("Failed to start Masakari exporter: %v", err)
	}
	defer cleanup()

	_, bodyBytes, err := httpGetRetry(defaultMetricsURL, 10, t)
	if err != nil {
		t.Fatalf("Failed to fetch metrics: %v", err)
	}
	body := string(bodyBytes)
	t.Logf("Metrics response body:\n%s", body)

	metricFamilies, err := parseMetrics(bodyBytes)
	if err != nil {
		failWithBody(t, body, "Failed to parse metrics response: %v", err)
	}

	t.Run("openstack_masakari_up_metric", func(t *testing.T) {
		sample, ok := findMetric(metricFamilies, "openstack_masakari_up", nil)
		if !ok {
			failWithBody(t, body, "Metric %q not found in metrics response", "openstack_masakari_up")
		}
		if sample.value != 1 {
			failWithBody(t, body, "openstack_masakari_up metric should have value 1 indicating service is up, got %v", sample.value)
		}
	})

	t.Run("openstack_masakari_core_metrics_present", func(t *testing.T) {
		for _, metric := range []string{
			"openstack_masakari_segments",
			"openstack_masakari_notifications",
			"openstack_masakari_collection_success",
		} {
			if _, ok := metricFamilies[metric]; !ok {
				failWithBody(t, body, "Expected Masakari metric %q not found", metric)
			}
		}
	})

	t.Run("masakari_collectors_succeeded", func(t *testing.T) {
		// up follows the other exporters: one successful collector is enough.
		// Check each group so a partial scrape cannot pass this integration test.
		for _, collector := range []string{"inventory", "notifications", "vmoves"} {
			sample, ok := findMetric(metricFamilies, "openstack_masakari_collection_success", map[string]string{"collector": collector})
			if !ok || sample.value != 1 {
				failWithBody(t, body, "Masakari collector %q did not succeed", collector)
			}
		}
	})

	t.Run("masakari_host_labels_present", func(t *testing.T) {
		// A fresh DevStack contains no failover segments or hosts. Resource
		// gauges are emitted only for existing inventory, unlike count metrics.
		if len(metricFamilies["openstack_masakari_host"]) == 0 {
			t.Skip("No Masakari hosts available for label validation")
		}
		for _, sample := range metricFamilies["openstack_masakari_host"] {
			if sample.labels["id"] != "" &&
				sample.labels["uuid"] != "" &&
				sample.labels["hostname"] != "" &&
				sample.labels["failover_segment_id"] != "" &&
				sample.labels["failover_segment_name"] != "" &&
				sample.labels["type"] != "" &&
				sample.labels["control_attributes"] != "" {
				for _, metric := range []string{"openstack_masakari_host_on_maintenance", "openstack_masakari_host_reserved"} {
					if _, ok := findMetric(metricFamilies, metric, map[string]string{"uuid": sample.labels["uuid"]}); !ok {
						failWithBody(t, body, "Missing host metric %q for %s", metric, sample.labels["uuid"])
					}
				}
				continue
			}
			failWithBody(t, body, "Masakari host metric lacks expected labels: %v", sample.labels)
		}
	})
}
