package integration

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	openstackutils "github.com/gophercloud/gophercloud/v2/openstack/utils"
	"github.com/openstack-exporter/openstack-exporter/exporters"
	"github.com/openstack-exporter/openstack-exporter/integration/clients"
	"github.com/openstack-exporter/openstack-exporter/integration/funcs"
	"github.com/openstack-exporter/openstack-exporter/utils"
)

// novaMaxMicroversion returns the highest compute microversion the cloud
// advertises.
func novaMaxMicroversion(t *testing.T, client *gophercloud.ServiceClient) string {
	t.Helper()

	versions, err := openstackutils.GetServiceVersions(context.Background(), client.ProviderClient, client.Endpoint, true)
	if err != nil {
		t.Fatalf("Failed to discover compute versions: %v", err)
	}
	maxMajor, maxMinor := 0, 0
	for _, v := range versions {
		if v.MaxMajor > maxMajor || (v.MaxMajor == maxMajor && v.MaxMinor > maxMinor) {
			maxMajor, maxMinor = v.MaxMajor, v.MaxMinor
		}
	}
	if maxMajor == 0 {
		t.Fatalf("Compute endpoint advertises no microversions: %+v", versions)
	}
	return fmt.Sprintf("%d.%d", maxMajor, maxMinor)
}

func microversionAtLeast(t *testing.T, current, required string) bool {
	t.Helper()

	ok, err := utils.IsMicroversionAtLeast(current, required)
	if err != nil {
		t.Fatalf("Failed to compare microversions: %v", err)
	}
	return ok
}

// requireNovaMicroversion checks the microversion the Nova exporter actually
// negotiated against the cloud: the pinned OS_COMPUTE_API_VERSION when set,
// otherwise the lower of the cloud's maximum and the exporter's ceiling. The
// metrics alone cannot tell the two CI runs apart.
func requireNovaMicroversion(t *testing.T, computeClient *gophercloud.ServiceClient) {
	t.Helper()

	exp, err := newOpenStackExporter("compute", slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("Failed to build the compute exporter: %v", err)
	}
	nova, ok := (*exp).(*exporters.NovaExporter)
	if !ok {
		t.Fatalf("Compute exporter is %T, want *exporters.NovaExporter", *exp)
	}
	negotiated := nova.ClientV2.Microversion

	if pinned, ok := os.LookupEnv("OS_COMPUTE_API_VERSION"); ok {
		t.Logf("OS_COMPUTE_API_VERSION=%s, negotiated %s", pinned, negotiated)
		if negotiated != pinned {
			t.Fatalf("Nova exporter uses microversion %s, want the pinned %s", negotiated, pinned)
		}
		return
	}

	cloudMax := novaMaxMicroversion(t, computeClient)
	want := exporters.NovaLatestSupportedMicroversion
	if !microversionAtLeast(t, cloudMax, want) {
		want = cloudMax
	}
	t.Logf("Cloud maximum %s, exporter ceiling %s, negotiated %s", cloudMax, exporters.NovaLatestSupportedMicroversion, negotiated)
	if negotiated != want {
		t.Fatalf("Nova exporter negotiated microversion %s, want %s", negotiated, want)
	}
	// On a cloud past 2.88 the default must leave the old 2.87 ceiling behind,
	// or this run would only repeat the pinned one.
	if microversionAtLeast(t, cloudMax, "2.88") && !microversionAtLeast(t, negotiated, "2.88") {
		t.Fatalf("Nova exporter negotiated %s on a cloud supporting %s; the default should go past 2.87", negotiated, cloudMax)
	}
}

func TestComputeIntegration(t *testing.T) {
	clients.RequireLong(t)

	computeClient, err := clients.NewComputeV2Client()
	if err != nil {
		t.Fatalf("Failed to build compute client: %v", err)
	}

	server, err := funcs.CreateServer(t, computeClient)
	if err != nil {
		t.Fatalf("Could not create test server: %v", err)
	}
	defer funcs.DeleteServer(t, computeClient, server)

	t.Run("nova_negotiated_microversion", func(t *testing.T) {
		requireNovaMicroversion(t, computeClient)
	})

	cleanup := startExporter(t, "compute")
	defer cleanup()
	metrics := scrapeLoggedMetrics(t, "")

	t.Run("nova_server_status_metric_present", func(t *testing.T) {
		metrics.requireMetric(t, "openstack_nova_server_status", labels{"id": server.ID})
	})

	t.Run("nova_total_vms_incremented", func(t *testing.T) {
		metrics.requireMinValue(t, "openstack_nova_total_vms", nil, 1)
	})

	t.Run("nova_server_local_gb_metric_present", func(t *testing.T) {
		metrics.requireMetric(t, "openstack_nova_server_local_gb", labels{"id": server.ID})
	})

	t.Run("nova_server_az_label_present", func(t *testing.T) {
		metrics.requireMetric(t, "openstack_nova_server_status", labels{
			"id":                server.ID,
			"availability_zone": server.AvailabilityZone,
		})
	})

	t.Run("nova_server_status_labels_present", func(t *testing.T) {
		metrics.requireLabels(t, "openstack_nova_server_status", labels{
			"id": server.ID, "name": server.Name, "status": "ACTIVE", "uuid": server.ID,
		}, "flavor_id", "tenant_id", "user_id", "host_id", "hypervisor_hostname")
	})

	t.Run("nova_running_vms_grouped_by_server_tenant", func(t *testing.T) {
		metrics.requireMinValue(t, "openstack_nova_running_vms", labels{
			"hostname":          server.HypervisorHostname,
			"availability_zone": server.AvailabilityZone,
			"tenant_id":         server.TenantID,
		}, 1)
	})

	// Hypervisor resource metrics come from Nova's os-hypervisors API, whose
	// resource fields were removed in microversion 2.88. They must carry real
	// values whichever microversion the exporter negotiated, never zeros.
	t.Run("nova_hypervisor_resource_metrics_have_values", func(t *testing.T) {
		hypervisor := labels{"hostname": server.HypervisorHostname}
		for _, metric := range []string{
			"openstack_nova_vcpus_available",
			"openstack_nova_vcpus_used",
			"openstack_nova_memory_available_bytes",
			"openstack_nova_memory_used_bytes",
			"openstack_nova_local_storage_available_bytes",
		} {
			t.Run(metric, func(t *testing.T) {
				metrics.requireMinValue(t, metric, hypervisor, 1)
			})
		}
		metrics.requireMetric(t, "openstack_nova_current_workload", hypervisor)
		metrics.requireMetric(t, "openstack_nova_free_disk_bytes", hypervisor)
	})

	// os-security-groups is gone from 2.36; the exporter reads it at 2.35.
	t.Run("nova_security_groups_present", func(t *testing.T) {
		metrics.requireMinValue(t, "openstack_nova_security_groups", nil, 1)
	})

	// Every microversion this job runs at is past 2.57, so Nova reports
	// neither network nor injected file quotas and the exporter must not
	// invent zeros for them.
	t.Run("nova_removed_quota_metrics_absent", func(t *testing.T) {
		for _, metric := range []string{
			"openstack_nova_quota_fixed_ips",
			"openstack_nova_quota_floating_ips",
			"openstack_nova_quota_security_group_rules",
			"openstack_nova_quota_security_groups",
			"openstack_nova_quota_injected_file_content_bytes",
			"openstack_nova_quota_injected_file_path_bytes",
			"openstack_nova_quota_injected_files",
		} {
			metrics.requireNoMetric(t, metric, nil)
		}
	})

	t.Run("nova_quota_instances_admin_in_use_present", func(t *testing.T) {
		metrics.requireMinValueWithLabels(t, "openstack_nova_quota_instances", labels{
			"tenant": "admin",
			"type":   "in_use",
		}, 1, "tenant_id")
	})

	t.Run("nova_quota_key_pairs_admin_limit_present", func(t *testing.T) {
		metrics.requireMinValueWithLabels(t, "openstack_nova_quota_key_pairs", labels{
			"tenant": "admin",
			"type":   "limit",
		}, 1, "tenant_id")
	})

	t.Run("nova_quota_admin_usage_metrics_present", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			metric    string
			quotaType string
			minValue  float64
		}{
			{name: "cores_in_use", metric: "openstack_nova_quota_cores", quotaType: "in_use", minValue: 1},
			{name: "ram_in_use", metric: "openstack_nova_quota_ram", quotaType: "in_use", minValue: 1},
			{name: "instances_limit", metric: "openstack_nova_quota_instances", quotaType: "limit", minValue: 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				metrics.requireMinValueWithLabels(t, tc.metric, labels{
					"tenant": "admin",
					"type":   tc.quotaType,
				}, tc.minValue, "tenant_id")
			})
		}
	})
}
