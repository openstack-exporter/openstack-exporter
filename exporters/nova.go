package exporters

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/aggregates"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/availabilityzones"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/flavors"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/hypervisors"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/limits"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/quotasets"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/secgroups"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/servers"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/services"
	"github.com/gophercloud/gophercloud/v2/openstack/compute/v2/usage"
	"github.com/openstack-exporter/openstack-exporter/utils"
	"github.com/prometheus/client_golang/prometheus"
)

// NovaLatestSupportedMicroversion is the latest microversion the Nova
// collectors are validated against: the maximum in 2025.1 Epoxy and 2025.2
// Flamingo. Collectors cap individual requests where Nova removed data they
// need (see withMaxMicroversion), so raising this does not lose metrics.
// Clouds with a lower maximum negotiate their maximum.
// See also: https://github.com/openstack-exporter/openstack-exporter/issues/651
const NovaLatestSupportedMicroversion = "2.100"

const (
	// novaHypervisorResourcesMaxMicroversion is the last microversion at which
	// GET /os-hypervisors/detail reports resource usage (vcpus, memory, disk,
	// current_workload, cpu_info...). Microversion 2.88 removed those fields in
	// favour of Placement. Nova keeps serving older microversions, so the
	// hypervisor request is capped here and never sees the 2.88 shape.
	novaHypervisorResourcesMaxMicroversion = "2.87"

	// novaSecurityGroupsMaxMicroversion is the last microversion at which Nova
	// serves the os-security-groups proxy API; from 2.36 it returns 404.
	novaSecurityGroupsMaxMicroversion = "2.35"
)

// novaRemovedMetrics lists metrics whose source fields Nova stopped returning
// at a microversion. When the negotiated microversion is at or above it, the
// metrics are not registered at all: the fields would decode as zero and the
// exporter would report a limit or usage of 0 that Nova never returned.
var novaRemovedMetrics = []struct {
	microversion string
	metrics      []string
	reason       string
}{
	{
		microversion: "2.36",
		metrics:      []string{"quota_fixed_ips", "quota_floating_ips", "quota_security_group_rules", "quota_security_groups"},
		reason:       "Nova no longer reports network quotas, use the neutron exporter quota metrics instead",
	},
	{
		microversion: "2.57",
		metrics:      []string{"quota_injected_file_content_bytes", "quota_injected_file_path_bytes", "quota_injected_files"},
		reason:       "Nova no longer reports personality (injected file) quotas",
	},
}

// novaMetricRemovedAt returns the microversion and reason for which Nova no
// longer provides data for the metric, if it does not at the given
// microversion.
func novaMetricRemovedAt(metric, microversion string) (string, string, bool) {
	for _, removed := range novaRemovedMetrics {
		if !slices.Contains(removed.metrics, metric) {
			continue
		}
		if ok, err := utils.IsMicroversionAtLeast(microversion, removed.microversion); err == nil && ok {
			return removed.microversion, removed.reason, true
		}
	}
	return "", "", false
}

// withMaxMicroversion returns client unchanged when its microversion is not
// above maxMicroversion, and otherwise a shallow copy that sends
// maxMicroversion. The shared client is never modified, so other collectors
// keep the negotiated microversion.
func withMaxMicroversion(client *gophercloud.ServiceClient, maxMicroversion string) *gophercloud.ServiceClient {
	above, err := utils.IsMicroversionAtLeast(client.Microversion, maxMicroversion)
	if err != nil || !above || client.Microversion == maxMicroversion {
		return client
	}
	capped := *client
	capped.Microversion = maxMicroversion
	return &capped
}

// novaSecurityGroupsMissing makes the missing os-security-groups API log once
// per process instead of on every scrape.
var novaSecurityGroupsMissing sync.Once

var knownServerStatuses = map[string]int{
	"ACTIVE":            0,
	"BUILD":             1,  // The server has not finished the original build process.
	"BUILD(spawning)":   2,  // The server has not finished the original build process but networking works (HP Cloud specific)
	"DELETED":           3,  // The server is deleted.
	"ERROR":             4,  // The server is in error.
	"HARD_REBOOT":       5,  // The server is hard rebooting.
	"PASSWORD":          6,  // The password is being reset on the server.
	"REBOOT":            7,  // The server is in a soft reboot state.
	"REBUILD":           8,  // The server is currently being rebuilt from an image.
	"RESCUE":            9,  // The server is in rescue mode.
	"RESIZE":            10, // Server is performing the differential copy of data that changed during its initial copy.
	"SHUTOFF":           11, // The virtual machine (VM) was powered down by the user, but not through the OpenStack Compute API.
	"SUSPENDED":         12, // The server is suspended, either by request or necessity.
	"UNKNOWN":           13, // The state of the server is unknown. Contact your cloud provider.
	"VERIFY_RESIZE":     14, // System is awaiting confirmation that the server is operational after a move or resize.
	"MIGRATING":         15, // The server is migrating. This is caused by a live migration (moving a server that is active) action.
	"PAUSED":            16, // The server is paused.
	"REVERT_RESIZE":     17, // The resize or migration of a server failed for some reason. The destination server is being cleaned up and the original source server is restarting.
	"SHELVED":           18, // The server is in shelved state. Depends on the shelve offload time, the server will be automatically shelved off loaded.
	"SHELVED_OFFLOADED": 19, // The shelved server is offloaded (removed from the compute host) and it needs unshelved action to be used again.
	"SOFT_DELETED":      20, // The server is marked as deleted but will remain in the cloud for some configurable amount of time.
}

func mapServerStatus(current string) int {
	return mapStatus(knownServerStatuses, current)
}

type NovaExporter struct {
	BaseOpenStackExporter
}

var (
	defaultNovaServerStatusLabels = []string{"id", "status", "name", "tenant_id", "user_id", "address_ipv4",
		"address_ipv6", "host_id", "hypervisor_hostname", "uuid", "availability_zone", "flavor_id", "flavor_name", "instance_libvirt"}

	defaultNovaHypervisorLabels = []string{"hostname", "availability_zone", "aggregates"}
	defaultNovaRunningVMLabels  = []string{"hostname", "availability_zone", "aggregates", "tenant_id"}
	defaultNovaLimitsLabels     = []string{"tenant", "tenant_id"}
	defaultNovaQuotaLabels      = []string{"type", "tenant", "tenant_id"}
)

var defaultNovaMetrics = []Metric{
	{Name: "flavors", Fn: ListFlavors},
	{Name: "flavor", Labels: []string{"id", "name", "vcpus", "ram", "disk", "is_public"}},
	{Name: "availability_zones", Fn: ListAZs},
	{Name: "security_groups", Fn: ListComputeSecGroups},
	{Name: "total_vms", Fn: ListAllServers},
	{Name: "agent_state", Labels: []string{"id", "hostname", "service", "adminState", "zone", "disabledReason"}, Fn: ListNovaAgentState},
	{Name: "running_vms", Labels: defaultNovaRunningVMLabels},
	{Name: "current_workload", Labels: defaultNovaHypervisorLabels, Fn: ListHypervisors},
	{Name: "vcpus_available", Labels: defaultNovaHypervisorLabels},
	{Name: "vcpus_used", Labels: defaultNovaHypervisorLabels},
	{Name: "memory_available_bytes", Labels: defaultNovaHypervisorLabels},
	{Name: "memory_used_bytes", Labels: defaultNovaHypervisorLabels},
	{Name: "local_storage_available_bytes", Labels: defaultNovaHypervisorLabels},
	{Name: "local_storage_used_bytes", Labels: defaultNovaHypervisorLabels},
	{Name: "free_disk_bytes", Labels: defaultNovaHypervisorLabels},
	{Name: "server_status", Labels: defaultNovaServerStatusLabels},
	{Name: "limits_vcpus_max", Labels: defaultNovaLimitsLabels, Fn: ListComputeLimits, Slow: true},
	{Name: "limits_vcpus_used", Labels: defaultNovaLimitsLabels},
	{Name: "limits_memory_max", Labels: defaultNovaLimitsLabels},
	{Name: "limits_memory_used", Labels: defaultNovaLimitsLabels},
	{Name: "limits_instances_used", Labels: defaultNovaLimitsLabels},
	{Name: "limits_instances_max", Labels: defaultNovaLimitsLabels},
	{Name: "server_local_gb", Labels: []string{"name", "id", "tenant_id"}, Fn: ListUsage, Slow: true},
	{Name: "quota_cores", Labels: defaultNovaQuotaLabels, Fn: ListQuotas},
	{Name: "quota_instances", Labels: defaultNovaQuotaLabels},
	{Name: "quota_key_pairs", Labels: defaultNovaQuotaLabels},
	{Name: "quota_metadata_items", Labels: defaultNovaQuotaLabels},
	{Name: "quota_ram", Labels: defaultNovaQuotaLabels},
	{Name: "quota_server_groups", Labels: defaultNovaQuotaLabels},
	{Name: "quota_server_group_members", Labels: defaultNovaQuotaLabels},
	{Name: "quota_fixed_ips", Labels: defaultNovaQuotaLabels},
	{Name: "quota_floating_ips", Labels: defaultNovaQuotaLabels},
	{Name: "quota_security_group_rules", Labels: defaultNovaQuotaLabels},
	{Name: "quota_security_groups", Labels: defaultNovaQuotaLabels},
	{Name: "quota_injected_file_content_bytes", Labels: defaultNovaQuotaLabels},
	{Name: "quota_injected_file_path_bytes", Labels: defaultNovaQuotaLabels},
	{Name: "quota_injected_files", Labels: defaultNovaQuotaLabels},
}

func NewNovaExporter(config *ExporterConfig, logger *slog.Logger) (*NovaExporter, error) {
	ctx := context.TODO()

	err := utils.SetupClientMicroversionV2(ctx, config.ClientV2, "OS_COMPUTE_API_VERSION", NovaLatestSupportedMicroversion, logger)
	if err != nil {
		return nil, err
	}

	exporter := NovaExporter{
		BaseOpenStackExporter{
			Name:           "nova",
			ExporterConfig: *config,
			logger:         logger,
		},
	}
	for _, metric := range defaultNovaMetrics {
		if metric.Name == "server_status" {
			metric.Labels = append(defaultNovaServerStatusLabels, config.NovaMetadataMapping.Labels...)
		}
		if removedAt, reason, removed := novaMetricRemovedAt(metric.Name, config.ClientV2.Microversion); removed {
			logger.Info("metric not available at the negotiated Nova microversion, not collecting it",
				"metric", metric.Name, "exporter", exporter.Name, "microversion", config.ClientV2.Microversion,
				"removed_in", removedAt, "reason", reason)
			continue
		}
		if exporter.isDeprecatedMetric(&metric) {
			continue
		}
		if !exporter.isSlowMetric(&metric) {
			exporter.AddMetric(metric.Name, metric.Fn, metric.Labels, metric.DeprecatedVersion, nil)
		}
	}

	return &exporter, nil
}

func ListNovaAgentState(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	var allServices []services.Service

	allPagesServices, err := services.List(exporter.ClientV2, services.ListOpts{}).AllPages(ctx)
	if err != nil {
		return err
	}

	if allServices, err = services.ExtractServices(allPagesServices); err != nil {
		return err
	}

	for _, service := range allServices {
		var state = 0
		if service.State == "up" {
			state = 1
		}
		ch <- prometheus.MustNewConstMetric(exporter.Metrics["agent_state"].Metric,
			prometheus.GaugeValue, float64(state), service.ID, service.Host, service.Binary, service.Status, service.Zone, service.DisabledReason)
	}

	return nil
}

func ListHypervisors(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	var allHypervisors []hypervisors.Hypervisor
	var allAggregates []aggregates.Aggregate
	var listOpts *hypervisors.ListOpts

	// Microversion 2.88 removed every resource field these metrics read. Ask
	// for the hypervisors at 2.87 at most, so a newer negotiated microversion
	// cannot turn them into zeros.
	client := withMaxMicroversion(exporter.ClientV2, novaHypervisorResourcesMaxMicroversion)

	// Hypervisors API supports paging with limit from microversion 2.33.
	// Keep explicit limit to avoid missing metrics on large clouds.
	if ok, _ := utils.IsMicroversionAtLeast(client.Microversion, "2.33"); ok {
		listOpts = &hypervisors.ListOpts{Limit: new(1000)}
	} else {
		listOpts = &hypervisors.ListOpts{}
	}

	allPagesHypervisors, err := hypervisors.List(client, listOpts).AllPages(ctx)
	if err != nil {
		return err
	}

	allHypervisors, err = hypervisors.ExtractHypervisors(allPagesHypervisors)
	if err != nil {
		return err
	}

	allPagesAggregates, err := aggregates.List(exporter.ClientV2).AllPages(ctx)
	if err != nil {
		return err
	}

	allAggregates, err = aggregates.ExtractAggregates(allPagesAggregates)
	if err != nil {
		return err
	}

	hostToAzMap := map[string]string{}     // map of hypervisors and in which AZ they are
	hostToAggrMap := map[string][]string{} // map of hypervisors and of which aggregates they are part of
	for _, a := range allAggregates {
		isAzAggregate := isAzAggregate(a)
		for _, h := range a.Hosts {
			// Map the AZ of this aggregate to each host part of this aggregate
			if a.AvailabilityZone != "" {
				hostToAzMap[h] = a.AvailabilityZone
			}
			// Map the aggregate name to each host part of this aggregate
			if !isAzAggregate {
				hostToAggrMap[h] = append(hostToAggrMap[h], a.Name)
			}
		}
	}

	for _, hypervisor := range allHypervisors {
		availabilityZone := ""
		if val, ok := hostToAzMap[hypervisor.Service.Host]; ok {
			availabilityZone = val
		}
		aggregates := aggregatesLabel(hypervisor.Service.Host, hostToAggrMap)
		ch <- prometheus.MustNewConstMetric(exporter.Metrics["current_workload"].Metric,
			prometheus.GaugeValue, float64(hypervisor.CurrentWorkload), hypervisor.HypervisorHostname, availabilityZone, aggregates)

		var vcpus int
		if !reflect.ValueOf(hypervisor.CPUInfo).IsZero() {
			vcpus = max(hypervisor.CPUInfo.Topology.Cells, 1) * hypervisor.CPUInfo.Topology.Sockets * hypervisor.CPUInfo.Topology.Cores * hypervisor.CPUInfo.Topology.Threads
		} else {
			vcpus = hypervisor.VCPUs
		}
		ch <- prometheus.MustNewConstMetric(exporter.Metrics["vcpus_available"].Metric,
			prometheus.GaugeValue, float64(vcpus), hypervisor.HypervisorHostname, availabilityZone, aggregates)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["vcpus_used"].Metric,
			prometheus.GaugeValue, float64(hypervisor.VCPUsUsed), hypervisor.HypervisorHostname, availabilityZone, aggregates)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["memory_available_bytes"].Metric,
			prometheus.GaugeValue, float64(hypervisor.MemoryMB*MEGABYTE), hypervisor.HypervisorHostname, availabilityZone, aggregates)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["memory_used_bytes"].Metric,
			prometheus.GaugeValue, float64(hypervisor.MemoryMBUsed*MEGABYTE), hypervisor.HypervisorHostname, availabilityZone, aggregates)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["local_storage_available_bytes"].Metric,
			prometheus.GaugeValue, float64(hypervisor.LocalGB*GIGABYTE), hypervisor.HypervisorHostname, availabilityZone, aggregates)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["local_storage_used_bytes"].Metric,
			prometheus.GaugeValue, float64(hypervisor.LocalGBUsed*GIGABYTE), hypervisor.HypervisorHostname, availabilityZone, aggregates)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["free_disk_bytes"].Metric,
			prometheus.GaugeValue, float64(hypervisor.FreeDiskGB*GIGABYTE), hypervisor.HypervisorHostname, availabilityZone, aggregates)

	}

	return nil
}

func ListFlavors(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	var allFlavors []flavors.Flavor

	allPagesFlavors, err := flavors.ListDetail(exporter.ClientV2, flavors.ListOpts{AccessType: "None"}).AllPages(ctx)
	if err != nil {
		return err
	}

	allFlavors, err = flavors.ExtractFlavors(allPagesFlavors)
	if err != nil {
		return err
	}

	ch <- prometheus.MustNewConstMetric(exporter.Metrics["flavors"].Metric,
		prometheus.GaugeValue, float64(len(allFlavors)))
	for _, f := range allFlavors {
		ch <- prometheus.MustNewConstMetric(exporter.Metrics["flavor"].Metric,
			prometheus.GaugeValue, 1, f.ID, f.Name, fmt.Sprintf("%v", f.VCPUs), fmt.Sprintf("%v", f.RAM), fmt.Sprintf("%v", f.Disk), fmt.Sprintf("%v", f.IsPublic))
	}

	return nil
}

func collectNovaQuotaDetail(ch chan<- prometheus.Metric, metric *prometheus.Desc, q quotasets.QuotaDetail, projectName, projectID string) {
	ch <- prometheus.MustNewConstMetric(metric, prometheus.GaugeValue, float64(q.InUse), "in_use", projectName, projectID)
	ch <- prometheus.MustNewConstMetric(metric, prometheus.GaugeValue, float64(q.Reserved), "reserved", projectName, projectID)
	ch <- prometheus.MustNewConstMetric(metric, prometheus.GaugeValue, float64(q.Limit), "limit", projectName, projectID)
}

func ListQuotas(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	allProjects, err := GetProjects(ctx, exporter)
	if err != nil {
		return err
	}

	for _, p := range allProjects {
		quotaSet, err := quotasets.GetDetail(ctx, exporter.ClientV2, p.ID).Extract()
		if err != nil {
			return err
		}

		quotas := map[string]quotasets.QuotaDetail{
			"quota_cores":                       quotaSet.Cores,
			"quota_instances":                   quotaSet.Instances,
			"quota_key_pairs":                   quotaSet.KeyPairs,
			"quota_metadata_items":              quotaSet.MetadataItems,
			"quota_ram":                         quotaSet.RAM,
			"quota_server_groups":               quotaSet.ServerGroups,
			"quota_server_group_members":        quotaSet.ServerGroupMembers,
			"quota_fixed_ips":                   quotaSet.FixedIPs,
			"quota_floating_ips":                quotaSet.FloatingIPs,
			"quota_security_group_rules":        quotaSet.SecurityGroupRules,
			"quota_security_groups":             quotaSet.SecurityGroups,
			"quota_injected_file_content_bytes": quotaSet.InjectedFileContentBytes,
			"quota_injected_file_path_bytes":    quotaSet.InjectedFilePathBytes,
			"quota_injected_files":              quotaSet.InjectedFiles,
		}
		for name, detail := range quotas {
			// Metrics Nova no longer reports at the negotiated microversion,
			// and disabled ones, are not registered.
			metric, ok := exporter.Metrics[name]
			if !ok {
				continue
			}
			collectNovaQuotaDetail(ch, metric.Metric, detail, p.Name, p.ID)
		}
	}
	return nil
}

func ListAZs(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	var allAZs []availabilityzones.AvailabilityZone

	allPagesAZs, err := availabilityzones.List(exporter.ClientV2).AllPages(ctx)
	if err != nil {
		return err
	}

	if allAZs, err = availabilityzones.ExtractAvailabilityZones(allPagesAZs); err != nil {
		return err
	}

	ch <- prometheus.MustNewConstMetric(exporter.Metrics["availability_zones"].Metric,
		prometheus.GaugeValue, float64(len(allAZs)))

	return nil
}

func ListComputeSecGroups(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	var allSecurityGroups []secgroups.SecurityGroup

	// Nova serves os-security-groups only up to microversion 2.35.
	client := withMaxMicroversion(exporter.ClientV2, novaSecurityGroupsMaxMicroversion)

	allPagesSecurityGroups, err := secgroups.List(client).AllPages(ctx)
	if gophercloud.ResponseCodeIs(err, http.StatusNotFound) {
		// The proxy API is gone from this deployment. Report nothing rather
		// than zero security groups.
		novaSecurityGroupsMissing.Do(func() {
			exporter.logger.Warn("Nova os-security-groups API not found, security_groups metric is not collected; use openstack_neutron_security_groups instead",
				"exporter", exporter.Name, "microversion", client.Microversion)
		})
		return nil
	}
	if err != nil {
		return err
	}

	if allSecurityGroups, err = secgroups.ExtractSecurityGroups(allPagesSecurityGroups); err != nil {
		return err
	}

	ch <- prometheus.MustNewConstMetric(exporter.Metrics["security_groups"].Metric,
		prometheus.GaugeValue, float64(len(allSecurityGroups)))

	return nil
}

func ListAllServers(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	type ServerWithExt = servers.Server

	var allServers []ServerWithExt
	serverListOption := getServerListOptions(exporter.TenantID)

	allPagesServers, err := servers.List(exporter.ClientV2, serverListOption).AllPages(ctx)
	if err != nil {
		return err
	}

	err = servers.ExtractServersInto(allPagesServers, &allServers)
	if err != nil {
		return err
	}

	// https://docs.openstack.org/api-ref/compute/#list-servers-detailed
	// ***
	// Up to micro-version 2.46 the server's detail data has only the flavor ID,
	// from 2.47 only the flavor name, so the other one comes from the flavor list.
	flavorMapper, err := newFlavorMapper(ctx, exporter.ClientV2)
	if err != nil {
		return err
	}

	ch <- prometheus.MustNewConstMetric(exporter.Metrics["total_vms"].Metric,
		prometheus.GaugeValue, float64(len(allServers)))

	if !exporter.MetricIsDisabled("running_vms") {
		runningVMs := map[novaRunningVMLabels]int{}
		for _, server := range allServers {
			if !strings.EqualFold(server.Status, "ACTIVE") {
				continue
			}
			labels := novaRunningVMLabels{
				hostname:         server.HypervisorHostname,
				availabilityZone: server.AvailabilityZone,
				tenantID:         server.TenantID,
			}
			runningVMs[labels]++
		}
		for labels, count := range runningVMs {
			ch <- prometheus.MustNewConstMetric(exporter.Metrics["running_vms"].Metric,
				prometheus.GaugeValue, float64(count), labels.hostname, labels.availabilityZone, "", labels.tenantID)
		}
	}

	// Server status metrics
	if !exporter.MetricIsDisabled("server_status") {
		for _, server := range allServers {
			flavorID, flavorName := flavorMapper.Resolve(server.Flavor)
			labelValues := []string{
				server.ID, server.Status, server.Name, server.TenantID,
				server.UserID, server.AccessIPv4, server.AccessIPv6, server.HostID, server.HypervisorHostname, server.ID,
				server.AvailabilityZone, flavorID, flavorName, server.InstanceName,
			}
			metadataValues := exporter.NovaMetadataMapping.Extract(server.Metadata)

			ch <- prometheus.MustNewConstMetric(exporter.Metrics["server_status"].Metric,
				prometheus.GaugeValue, float64(mapServerStatus(server.Status)), append(labelValues, metadataValues...)...)
		}
	}
	return nil
}

type novaRunningVMLabels struct {
	hostname         string
	availabilityZone string
	tenantID         string
}

func ListComputeLimits(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	allProjects, err := GetProjects(ctx, exporter)
	if err != nil {
		return err
	}

	for _, p := range allProjects {
		// Limits are obtained from the nova API, so now we can just use this exporter's client
		limitGetOpts := limits.GetOpts{TenantID: p.ID}
		if p.ID == exporter.TenantID {
			limitGetOpts = limits.GetOpts{}
		}

		limits, err := limits.Get(ctx, exporter.ClientV2, limitGetOpts).Extract()
		if err != nil {
			return err
		}

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["limits_vcpus_max"].Metric,
			prometheus.GaugeValue, float64(limits.Absolute.MaxTotalCores), p.Name, p.ID)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["limits_vcpus_used"].Metric,
			prometheus.GaugeValue, float64(limits.Absolute.TotalCoresUsed), p.Name, p.ID)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["limits_memory_max"].Metric,
			prometheus.GaugeValue, float64(limits.Absolute.MaxTotalRAMSize), p.Name, p.ID)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["limits_memory_used"].Metric,
			prometheus.GaugeValue, float64(limits.Absolute.TotalRAMUsed), p.Name, p.ID)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["limits_instances_used"].Metric,
			prometheus.GaugeValue, float64(limits.Absolute.TotalInstancesUsed), p.Name, p.ID)

		ch <- prometheus.MustNewConstMetric(exporter.Metrics["limits_instances_max"].Metric,
			prometheus.GaugeValue, float64(limits.Absolute.MaxTotalInstances), p.Name, p.ID)
	}

	return nil
}

// ListUsage add metrics about usage
func ListUsage(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	allPagesUsage, err := usage.AllTenants(exporter.ClientV2, usage.AllTenantsOpts{Detailed: true}).AllPages(ctx)
	if err != nil {
		return err
	}

	allTenantsUsage, err := usage.ExtractAllTenants(allPagesUsage)
	if err != nil {
		return err
	}

	// Server status metrics
	for _, tenant := range allTenantsUsage {
		for _, server := range tenant.ServerUsages {
			ch <- prometheus.MustNewConstMetric(exporter.Metrics["server_local_gb"].Metric,
				prometheus.GaugeValue, float64(server.LocalGB), server.Name, server.InstanceID, tenant.TenantID)
		}
	}

	return nil
}

func getServerListOptions(tenantID string) servers.ListOpts {
	if tenantID == "" {
		return servers.ListOpts{AllTenants: true}
	}
	return servers.ListOpts{TenantID: tenantID}
}

// Help function to determine if this aggregate has only the 'availability_zone' metadata
// attribute set. If so, the only purpose of the aggregate is to set the AZ for its member hosts.
func isAzAggregate(a aggregates.Aggregate) bool {
	if len(a.Metadata) == 1 {
		if _, ok := a.Metadata["availability_zone"]; ok {
			return true
		}
	}
	return false
}

func aggregatesLabel(h string, hostToAggrMap map[string][]string) string {
	if aggregates, ok := hostToAggrMap[h]; ok {
		slices.Sort(aggregates)
		return strings.Join(aggregates, ",")
	}
	return ""
}

// flavorMapper helper storage to map between Flavor Name and ID
type flavorMapper struct {
	idByName map[string]string
	nameByID map[string]string
}

func newFlavorMapper(ctx context.Context, cli *gophercloud.ServiceClient) (*flavorMapper, error) {
	allPagesFlavors, err := flavors.ListDetail(cli, flavors.ListOpts{AccessType: "None"}).AllPages(ctx)
	if err != nil {
		return nil, err
	}

	allFlavors, err := flavors.ExtractFlavors(allPagesFlavors)
	if err != nil {
		return nil, err
	}

	m := &flavorMapper{
		idByName: make(map[string]string, len(allFlavors)),
		nameByID: make(map[string]string, len(allFlavors)),
	}
	for _, f := range allFlavors {
		// flavor name is unique, making it suitable as a key
		m.idByName[f.Name] = f.ID
		m.nameByID[f.ID] = f.Name
	}

	return m, nil
}

// Resolve returns the ID and the name of a server's flavor.
// The half that Nova did not return is empty for a flavor that is no longer in the flavor list.
func (m *flavorMapper) Resolve(flavor map[string]any) (id, name string) {
	if v, ok := flavor["id"]; ok {
		id = fmt.Sprintf("%v", v)
		return id, m.nameByID[id]
	}

	name, _ = flavor["original_name"].(string)
	return m.idByName[name], name
}
