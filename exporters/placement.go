package exporters

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/placement/v1/resourceproviders"
	"github.com/prometheus/client_golang/prometheus"
)

type PlacementExporter struct {
	BaseOpenStackExporter
}

var placementResourceLabels = []string{"hostname", "resourcetype"}
var placementAllocationLabels = []string{"hostname", "uuid", "resourcetype"}

var defaultPlacementMetrics = []Metric{
	{Name: "resource_provider_info", Labels: []string{"hostname", "uuid", "root_provider_name", "root_provider_uuid"}},
	{Name: "resource_total", Fn: ListPlacementResourceProviders, Labels: placementResourceLabels},
	{Name: "resource_allocation_ratio", Labels: placementResourceLabels},
	{Name: "resource_generation", Labels: placementResourceLabels},
	{Name: "resource_reserved", Labels: placementResourceLabels},
	{Name: "resource_usage", Labels: placementResourceLabels},
	{Name: "resource_provider_allocations", Labels: placementAllocationLabels},
}

func NewPlacementExporter(config *ExporterConfig, logger *slog.Logger) (*PlacementExporter, error) {
	exporter := PlacementExporter{
		BaseOpenStackExporter{
			Name:           "placement",
			ExporterConfig: *config,
			logger:         logger,
		},
	}
	for _, metric := range defaultPlacementMetrics {
		if exporter.isDeprecatedMetric(&metric) {
			continue
		}
		if !exporter.isSlowMetric(&metric) {
			exporter.AddMetric(metric.Name, metric.Fn, metric.Labels, metric.DeprecatedVersion, nil)
		}
	}
	return &exporter, nil
}

func ListPlacementResourceProviders(ctx context.Context, exporter *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	info := exporter.Metrics["resource_provider_info"]
	allResourceProviders, err := listPlacementProviders(ctx, exporter.ClientV2, info != nil)
	if err != nil {
		return err
	}
	if info != nil {
		emitProviderInfo(info.Metric, allResourceProviders, ch)
	}
	for _, resourceprovider := range allResourceProviders {
		inventoryResult, err := resourceproviders.GetInventories(ctx, exporter.ClientV2, resourceprovider.UUID).Extract()
		if err != nil {
			return err
		}

		for k, v := range inventoryResult.Inventories {
			emitPlacementResourceMetric(exporter, ch, "resource_total", float64(v.Total), resourceprovider.Name, k)
			emitPlacementResourceMetric(exporter, ch, "resource_allocation_ratio", float64(v.AllocationRatio), resourceprovider.Name, k)
			emitPlacementResourceMetric(exporter, ch, "resource_generation", float64(inventoryResult.ResourceProviderGeneration), resourceprovider.Name, k)
			emitPlacementResourceMetric(exporter, ch, "resource_reserved", float64(v.Reserved), resourceprovider.Name, k)
		}

		usagesResult, err := resourceproviders.GetUsages(ctx, exporter.ClientV2, resourceprovider.UUID).Extract()
		if err != nil {
			return err
		}

		for k, v := range usagesResult.Usages {
			emitPlacementResourceMetric(exporter, ch, "resource_usage", float64(v), resourceprovider.Name, k)
		}

		if _, ok := exporter.Metrics["resource_provider_allocations"]; ok {
			allocationsResult, err := resourceproviders.GetAllocations(ctx, exporter.ClientV2, resourceprovider.UUID).Extract()
			if err != nil {
				return err
			}

			for consumerID, allocation := range allocationsResult.Allocations {
				for resourceClass, amount := range allocation.Resources {
					ch <- prometheus.MustNewConstMetric(
						exporter.Metrics["resource_provider_allocations"].Metric,
						prometheus.GaugeValue,
						float64(amount),
						resourceprovider.Name,
						consumerID,
						resourceClass,
					)
				}
			}
		}
	}

	return nil

}

func emitPlacementResourceMetric(
	exporter *BaseOpenStackExporter,
	ch chan<- prometheus.Metric,
	metricName string,
	value float64,
	hostname string,
	resourceType string,
) {
	ch <- prometheus.MustNewConstMetric(
		exporter.Metrics[metricName].Metric,
		prometheus.GaugeValue,
		value,
		hostname,
		resourceType,
	)
}

// Request the hierarchy only for the provider list. Keep the client's
// configured version for all other requests, including allocations.
func listPlacementProviders(ctx context.Context, client *gophercloud.ServiceClient, hierarchy bool) ([]resourceproviders.ResourceProvider, error) {
	listClient := *client
	if hierarchy && listClient.Microversion == "" {
		listClient.Microversion = os.Getenv("OS_PLACEMENT_API_VERSION")
	}
	negotiate := hierarchy && listClient.Microversion == ""
	if negotiate {
		listClient.Microversion = "1.14"
	}
	pages, err := resourceproviders.List(&listClient, resourceproviders.ListOpts{}).AllPages(ctx)
	if negotiate && gophercloud.ResponseCodeIs(err, http.StatusNotAcceptable) {
		// Pre-Queens deployments only have flat providers.
		pages, err = resourceproviders.List(client, resourceproviders.ListOpts{}).AllPages(ctx)
	}
	if err != nil {
		return nil, err
	}
	return resourceproviders.ExtractResourceProviders(pages)
}

func emitProviderInfo(desc *prometheus.Desc, providers []resourceproviders.ResourceProvider, ch chan<- prometheus.Metric) {
	names := make(map[string]string, len(providers))
	for _, p := range providers {
		names[p.UUID] = p.Name
	}
	for _, p := range providers {
		if p.Name == "" || p.UUID == "" {
			continue
		}
		root := p.RootProviderUUID
		if root == "" {
			if p.ParentProviderUUID != "" {
				continue
			}
			root = p.UUID
		}
		// The root UUID remains useful even if the list omits the root itself.
		ch <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1, p.Name, p.UUID, names[root], root)
	}
}
