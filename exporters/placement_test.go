package exporters

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type PlacementTestSuite struct {
	BaseOpenStackTestSuite
}

var placementExpected = `
# HELP openstack_placement_resource_allocation_ratio resource_allocation_ratio
# TYPE openstack_placement_resource_allocation_ratio gauge
openstack_placement_resource_allocation_ratio{hostname="cmp-1-svr8204.localdomain",resourcetype="DISK_GB"} 1.2000000476837158
openstack_placement_resource_allocation_ratio{hostname="cmp-1-svr8204.localdomain",resourcetype="MEMORY_MB"} 1.2999999523162842
openstack_placement_resource_allocation_ratio{hostname="cmp-1-svr8204.localdomain",resourcetype="VCPU"} 3
openstack_placement_resource_allocation_ratio{hostname="cmp-5-svr8208.localdomain",resourcetype="DISK_GB"} 1.2000000476837158
openstack_placement_resource_allocation_ratio{hostname="cmp-5-svr8208.localdomain",resourcetype="MEMORY_MB"} 1
openstack_placement_resource_allocation_ratio{hostname="cmp-5-svr8208.localdomain",resourcetype="PCPU"} 1
# HELP openstack_placement_resource_generation resource_generation
# TYPE openstack_placement_resource_generation gauge
openstack_placement_resource_generation{hostname="cmp-1-svr8204.localdomain",resourcetype="DISK_GB"} 20
openstack_placement_resource_generation{hostname="cmp-1-svr8204.localdomain",resourcetype="MEMORY_MB"} 20
openstack_placement_resource_generation{hostname="cmp-1-svr8204.localdomain",resourcetype="VCPU"} 20
openstack_placement_resource_generation{hostname="cmp-5-svr8208.localdomain",resourcetype="DISK_GB"} 12
openstack_placement_resource_generation{hostname="cmp-5-svr8208.localdomain",resourcetype="MEMORY_MB"} 12
openstack_placement_resource_generation{hostname="cmp-5-svr8208.localdomain",resourcetype="PCPU"} 12
# HELP openstack_placement_resource_provider_allocations resource_provider_allocations
# TYPE openstack_placement_resource_provider_allocations gauge
openstack_placement_resource_provider_allocations{hostname="cmp-1-svr8204.localdomain",resourcetype="DISK_GB",uuid="a0b15655-e674-4e63-aa64-cde2f5de4402"} 40
openstack_placement_resource_provider_allocations{hostname="cmp-1-svr8204.localdomain",resourcetype="MEMORY_MB",uuid="a0b15655-e674-4e63-aa64-cde2f5de4402"} 4096
openstack_placement_resource_provider_allocations{hostname="cmp-1-svr8204.localdomain",resourcetype="VCPU",uuid="a0b15655-e674-4e63-aa64-cde2f5de4402"} 2
openstack_placement_resource_provider_allocations{hostname="cmp-1-svr8204.localdomain",resourcetype="DISK_GB",uuid="b3c94dec-88e6-4e6a-9a82-7f10a81b5a5e"} 80
openstack_placement_resource_provider_allocations{hostname="cmp-1-svr8204.localdomain",resourcetype="MEMORY_MB",uuid="b3c94dec-88e6-4e6a-9a82-7f10a81b5a5e"} 8192
openstack_placement_resource_provider_allocations{hostname="cmp-1-svr8204.localdomain",resourcetype="VCPU",uuid="b3c94dec-88e6-4e6a-9a82-7f10a81b5a5e"} 4
# HELP openstack_placement_resource_reserved resource_reserved
# TYPE openstack_placement_resource_reserved gauge
openstack_placement_resource_reserved{hostname="cmp-1-svr8204.localdomain",resourcetype="DISK_GB"} 0
openstack_placement_resource_reserved{hostname="cmp-1-svr8204.localdomain",resourcetype="MEMORY_MB"} 8192
openstack_placement_resource_reserved{hostname="cmp-1-svr8204.localdomain",resourcetype="VCPU"} 0
openstack_placement_resource_reserved{hostname="cmp-5-svr8208.localdomain",resourcetype="DISK_GB"} 0
openstack_placement_resource_reserved{hostname="cmp-5-svr8208.localdomain",resourcetype="MEMORY_MB"} 8192
openstack_placement_resource_reserved{hostname="cmp-5-svr8208.localdomain",resourcetype="PCPU"} 0
# HELP openstack_placement_resource_provider_info resource_provider_info
# TYPE openstack_placement_resource_provider_info gauge
openstack_placement_resource_provider_info{hostname="cmp-1-svr8204.localdomain",root_provider_name="cmp-1-svr8204.localdomain",root_provider_uuid="b985be15-99bf-4baf-9ef7-3ef166cd7f31",uuid="b985be15-99bf-4baf-9ef7-3ef166cd7f31"} 1
openstack_placement_resource_provider_info{hostname="cmp-5-svr8208.localdomain",root_provider_name="cmp-5-svr8208.localdomain",root_provider_uuid="328c9f0a-5a3c-4ad6-9347-689eb7632d7b",uuid="328c9f0a-5a3c-4ad6-9347-689eb7632d7b"} 1
# HELP openstack_placement_resource_total resource_total
# TYPE openstack_placement_resource_total gauge
openstack_placement_resource_total{hostname="cmp-1-svr8204.localdomain",resourcetype="DISK_GB"} 2047
openstack_placement_resource_total{hostname="cmp-1-svr8204.localdomain",resourcetype="MEMORY_MB"} 772447
openstack_placement_resource_total{hostname="cmp-1-svr8204.localdomain",resourcetype="VCPU"} 96
openstack_placement_resource_total{hostname="cmp-5-svr8208.localdomain",resourcetype="DISK_GB"} 2047
openstack_placement_resource_total{hostname="cmp-5-svr8208.localdomain",resourcetype="MEMORY_MB"} 772447
openstack_placement_resource_total{hostname="cmp-5-svr8208.localdomain",resourcetype="PCPU"} 96
# HELP openstack_placement_resource_usage resource_usage
# TYPE openstack_placement_resource_usage gauge
openstack_placement_resource_usage{hostname="cmp-1-svr8204.localdomain",resourcetype="DISK_GB"} 6969
openstack_placement_resource_usage{hostname="cmp-1-svr8204.localdomain",resourcetype="MEMORY_MB"} 1945
openstack_placement_resource_usage{hostname="cmp-1-svr8204.localdomain",resourcetype="VCPU"} 10
openstack_placement_resource_usage{hostname="cmp-5-svr8208.localdomain",resourcetype="DISK_GB"} 0
openstack_placement_resource_usage{hostname="cmp-5-svr8208.localdomain",resourcetype="MEMORY_MB"} 0
openstack_placement_resource_usage{hostname="cmp-5-svr8208.localdomain",resourcetype="PCPU"} 0
# HELP openstack_placement_up up
# TYPE openstack_placement_up gauge
openstack_placement_up 1
`

func (suite *PlacementTestSuite) TestPlacementExporter() {
	err := testutil.CollectAndCompare(*suite.Exporter, strings.NewReader(placementExpected))
	assert.NoError(suite.T(), err)
}

func TestPlacementProviderListVersion(t *testing.T) {
	for _, tc := range []struct {
		name, configured, env string
		disabled              bool
		headers               []string
	}{
		{"hierarchy", "", "", false, []string{"placement 1.14"}},
		{"legacy", "", "", false, []string{"placement 1.14", ""}},
		{"configured", "1.39", "1.14", false, []string{"placement 1.39"}},
		{"override", "", "1.0", false, []string{"placement 1.0"}},
		{"info disabled", "", "", true, []string{""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("OS_PLACEMENT_API_VERSION", tc.env)
			requests := make(chan string, 3)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/resource_providers", r.URL.Path)
				header := r.Header.Get("OpenStack-API-Version")
				requests <- header
				if tc.name == "legacy" && header != "" {
					w.WriteHeader(http.StatusNotAcceptable)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"resource_providers":[{"name":"node","uuid":"root"}]}`))
			}))
			defer server.Close()
			client := &gophercloud.ServiceClient{ProviderClient: &gophercloud.ProviderClient{}, Endpoint: server.URL + "/", Type: "placement", Microversion: tc.configured}
			providers, err := listPlacementProviders(context.Background(), client, !tc.disabled)
			require.NoError(t, err)
			require.Len(t, providers, 1)
			assert.Equal(t, tc.configured, client.Microversion)
			require.Len(t, requests, len(tc.headers))
			for _, expected := range tc.headers {
				assert.Equal(t, expected, <-requests)
			}
		})
	}
}

func TestPlacementProviderHierarchy(t *testing.T) {
	t.Setenv("OS_PLACEMENT_API_VERSION", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("OpenStack-API-Version") != "placement 1.14" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"resource_providers":[
			{"name":"vgpu","uuid":"child","parent_provider_uuid":"pci","root_provider_uuid":"root"},
			{"name":"pci","uuid":"pci","parent_provider_uuid":"root","root_provider_uuid":"root"},
			{"name":"compute","uuid":"root","root_provider_uuid":"root"},
			{"name":"storage","uuid":"pool"},
			{"name":"orphan","uuid":"gpu","root_provider_uuid":"missing"},
			{"name":"","uuid":"invalid"}
		]}`))
	}))
	defer server.Close()
	client := &gophercloud.ServiceClient{ProviderClient: &gophercloud.ProviderClient{}, Endpoint: server.URL + "/", Type: "placement"}
	providers, err := listPlacementProviders(context.Background(), client, true)
	require.NoError(t, err)
	desc := prometheus.NewDesc("provider_info", "provider_info", []string{"hostname", "uuid", "root_provider_name", "root_provider_uuid"}, nil)
	metrics := make(chan prometheus.Metric, len(providers))
	emitProviderInfo(desc, providers, metrics)
	close(metrics)
	var got []prometheus.Labels
	for metric := range metrics {
		var sample dto.Metric
		require.NoError(t, metric.Write(&sample))
		labels := prometheus.Labels{}
		for _, label := range sample.Label {
			labels[label.GetName()] = label.GetValue()
		}
		got = append(got, labels)
	}
	assert.ElementsMatch(t, []prometheus.Labels{
		{"hostname": "vgpu", "uuid": "child", "root_provider_name": "compute", "root_provider_uuid": "root"},
		{"hostname": "pci", "uuid": "pci", "root_provider_name": "compute", "root_provider_uuid": "root"},
		{"hostname": "compute", "uuid": "root", "root_provider_name": "compute", "root_provider_uuid": "root"},
		{"hostname": "storage", "uuid": "pool", "root_provider_name": "storage", "root_provider_uuid": "pool"},
		{"hostname": "orphan", "uuid": "gpu", "root_provider_name": "", "root_provider_uuid": "missing"},
	}, got)
}
