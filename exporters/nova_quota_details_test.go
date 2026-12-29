package exporters

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/jarcoal/httpmock"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/require"
)

func (suite *NovaTestSuite) TestMetadataCount() {
	t := suite.T()
	t.Setenv("OS_EXPORTER_QUOTA_DETAILS", "true")
	e := (*suite.Exporter).(*NovaExporter)
	registerNovaDetails(&e.BaseOpenStackExporter)
	const name = "openstack_nova_server_metadata_items"
	require.NoError(t, testutil.CollectAndCompare(e, strings.NewReader(`
# HELP openstack_nova_server_metadata_items server_metadata_items
# TYPE openstack_nova_server_metadata_items gauge
openstack_nova_server_metadata_items{server_id="2ce4c5b3-2866-4972-93ce-77a2ea46a7f9",tenant_id="6f70656e737461636b20342065766572"} 1
`), name))
}

func TestKeyPairCount(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()
	c := &gophercloud.ServiceClient{ProviderClient: &gophercloud.ProviderClient{}, Endpoint: "http://compute/", Type: "compute", Microversion: "2.87"}
	const first = "http://compute/os-keypairs?limit=100&user_id=user"
	const next = "http://compute/os-keypairs?limit=100&marker=one&user_id=user"
	page := httpmock.NewStringResponder(http.StatusOK, `{"keypairs":[{"keypair":{"name":"one"}}],"keypairs_links":[{"rel":"next"}]}`)
	httpmock.RegisterResponder("GET", first, page)
	httpmock.RegisterResponder("GET", next, httpmock.NewStringResponder(200, `{"keypairs":[{"keypair":{"name":"two"}}]}`))
	n, err := countKeyPairs(context.Background(), c, "user")
	require.NoError(t, err)
	require.Equal(t, 2, n)
	httpmock.RegisterResponder("GET", next, page)
	_, err = countKeyPairs(context.Background(), c, "user")
	require.Error(t, err)
	httpmock.RegisterResponder("GET", first, httpmock.NewStringResponder(403, "forbidden"))
	_, err = countKeyPairs(context.Background(), c, "user")
	require.Error(t, err)
	httpmock.RegisterResponder("GET", first, httpmock.NewStringResponder(200, `{"keypairs":[]}`))
	n, err = countKeyPairs(context.Background(), c, "user")
	require.NoError(t, err)
	require.Zero(t, n)
}

func TestKeyPairScope(t *testing.T) {
	t.Setenv("OS_EXPORTER_KEYPAIR_USAGE", "true")
	t.Setenv("OS_EXPORTER_QUOTA_DETAILS", "false")
	for _, cfg := range []ExporterConfig{{TenantID: "project"}, {DisableSlowMetrics: true}} {
		e := BaseOpenStackExporter{ExporterConfig: cfg}
		registerNovaDetails(&e)
		require.Empty(t, e.Metrics)
	}
}
