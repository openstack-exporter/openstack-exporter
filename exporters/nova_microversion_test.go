package exporters

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/jarcoal/httpmock"
	"github.com/openstack-exporter/openstack-exporter/utils"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

// NovaMicroversionTestSuite runs the Nova exporter against a mocked Nova
// whose maximum microversion is MaxMicroversion and that answers each
// request in the shape of the microversion the request asked for:
//
//   - os-hypervisors/detail drops the resource fields from 2.88,
//   - os-security-groups returns 404 from 2.36,
//   - os-quota-sets drops the network quotas from 2.36 and the personality
//     quotas from 2.57.
type NovaMicroversionTestSuite struct {
	BaseOpenStackTestSuite
	MaxMicroversion string

	mu   sync.Mutex
	seen map[string][]string // request path -> microversions requested
}

func (suite *NovaMicroversionTestSuite) SetupTest() {
	suite.seen = map[string][]string{}
	suite.BeforeExporter = suite.installNovaEmulation
	suite.BaseOpenStackTestSuite.SetupTest()
}

func (suite *NovaMicroversionTestSuite) record(req *http.Request) string {
	microversion := req.Header.Get("X-OpenStack-Nova-API-Version")
	suite.mu.Lock()
	defer suite.mu.Unlock()
	suite.seen[req.URL.Path] = append(suite.seen[req.URL.Path], microversion)
	return microversion
}

func (suite *NovaMicroversionTestSuite) requested(path string) []string {
	suite.mu.Lock()
	defer suite.mu.Unlock()
	return suite.seen[path]
}

// atLeast reports whether the microversion of a request is at least
// required. A request without a microversion gets Nova's minimum, 2.1.
func atLeast(microversion, required string) bool {
	if microversion == "" {
		microversion = "2.1"
	}
	ok, err := utils.IsMicroversionAtLeast(microversion, required)
	if err != nil {
		panic(err)
	}
	return ok
}

// jsonResponse builds a response to req. Gophercloud's pager reads the
// request URL back from the response, so it must be set.
func jsonResponse(req *http.Request, status int, body any) *http.Response {
	resp, err := httpmock.NewJsonResponse(status, body)
	if err != nil {
		panic(err)
	}
	resp.Request = req
	return resp
}

func (suite *NovaMicroversionTestSuite) readFixture(name string) map[string]any {
	data, err := os.ReadFile(suite.FixturePath(name))
	suite.Require().NoError(err)
	var body map[string]any
	suite.Require().NoError(json.Unmarshal(data, &body))
	return body
}

func (suite *NovaMicroversionTestSuite) installNovaEmulation() {
	httpmock.RegisterResponder("GET", suite.MakeURL("/compute/", ""), func(req *http.Request) (*http.Response, error) {
		return jsonResponse(req, 200, map[string]any{"versions": []any{map[string]any{
			"id":          "v2.1",
			"links":       []any{map[string]any{"href": suite.MakeURL("/compute/v2.1/", ""), "rel": "self"}},
			"status":      "CURRENT",
			"version":     suite.MaxMicroversion,
			"min_version": "2.1",
		}}}), nil
	})

	legacyHypervisors := suite.readFixture("nova_os_hypervisors")
	modernHypervisors := suite.readFixture("nova_os_hypervisors_v2_88")
	httpmock.RegisterResponder("GET", suite.MakeURL("/compute/os-hypervisors/detail", ""), func(req *http.Request) (*http.Response, error) {
		if atLeast(suite.record(req), "2.88") {
			return jsonResponse(req, 200, modernHypervisors), nil
		}
		return jsonResponse(req, 200, legacyHypervisors), nil
	})

	securityGroups := suite.readFixture("nova_os_security_groups")
	httpmock.RegisterResponder("GET", suite.MakeURL("/compute/os-security-groups", ""), func(req *http.Request) (*http.Response, error) {
		if atLeast(suite.record(req), "2.36") {
			return jsonResponse(req, 404, map[string]any{"itemNotFound": map[string]any{"code": 404, "message": "The resource could not be found."}}), nil
		}
		return jsonResponse(req, 200, securityGroups), nil
	})

	servers := suite.readFixture("nova_os_servers")
	httpmock.RegisterResponder("GET", suite.MakeURL("/compute/servers/detail?all_tenants=true", ""), func(req *http.Request) (*http.Response, error) {
		suite.record(req)
		return jsonResponse(req, 200, servers), nil
	})

	for path, fixture := range fixtures {
		if !strings.HasPrefix(path, "/compute/os-quota-sets/") {
			continue
		}
		quotas := suite.readFixture(fixture)
		httpmock.RegisterResponder("GET", suite.MakeURL(path, ""), func(req *http.Request) (*http.Response, error) {
			microversion := suite.record(req)
			quotaSet := map[string]any{}
			for k, v := range quotas["quota_set"].(map[string]any) {
				switch k {
				case "fixed_ips", "floating_ips", "security_group_rules", "security_groups", "networks":
					if atLeast(microversion, "2.36") {
						continue
					}
				case "injected_files", "injected_file_content_bytes", "injected_file_path_bytes":
					if atLeast(microversion, "2.57") {
						continue
					}
				}
				quotaSet[k] = v
			}
			return jsonResponse(req, 200, map[string]any{"quota_set": quotaSet}), nil
		})
	}
}

// negotiated is the microversion the exporter is expected to settle on.
func (suite *NovaMicroversionTestSuite) negotiated() string {
	return minMicroversion(suite.MaxMicroversion, NovaLatestSupportedMicroversion)
}

func minMicroversion(a, b string) string {
	if atLeast(a, b) {
		return b
	}
	return a
}

// expectedMetrics is the output of the default suite minus the metrics Nova
// does not report at the negotiated microversion.
func (suite *NovaMicroversionTestSuite) expectedMetrics(drop ...string) string {
	for _, removed := range novaRemovedMetrics {
		if atLeast(suite.negotiated(), removed.microversion) {
			drop = append(drop, removed.metrics...)
		}
	}
	var kept []string
	for _, line := range strings.SplitAfter(novaExpectedUp, "\n") {
		dropped := false
		for _, name := range drop {
			if strings.Contains(line, "openstack_nova_"+name+" ") || strings.Contains(line, "openstack_nova_"+name+"{") {
				dropped = true
				break
			}
		}
		if !dropped {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "")
}

func (suite *NovaMicroversionTestSuite) TestNegotiatedMicroversion() {
	exporter := (*suite.Exporter).(*NovaExporter)
	suite.Equal(suite.negotiated(), exporter.ClientV2.Microversion)
}

func (suite *NovaMicroversionTestSuite) TestMetrics() {
	err := testutil.CollectAndCompare(*suite.Exporter, strings.NewReader(suite.expectedMetrics()))
	suite.NoError(err)

	// Hypervisor resources are always read at 2.87 at most, so they keep
	// their values whatever the negotiated microversion is.
	for _, microversion := range suite.requested("/compute/os-hypervisors/detail") {
		suite.Equal(minMicroversion(suite.negotiated(), novaHypervisorResourcesMaxMicroversion), microversion, "os-hypervisors/detail")
	}
	// os-security-groups is read at 2.35 at most.
	for _, microversion := range suite.requested("/compute/os-security-groups") {
		suite.Equal(minMicroversion(suite.negotiated(), novaSecurityGroupsMaxMicroversion), microversion, "os-security-groups")
	}
	// Everything else uses the negotiated microversion.
	suite.NotEmpty(suite.requested("/compute/servers/detail"))
	for _, microversion := range suite.requested("/compute/servers/detail") {
		suite.Equal(suite.negotiated(), microversion, "servers/detail")
	}
}

func (suite *NovaMicroversionTestSuite) TestSecurityGroupsNotFound() {
	httpmock.RegisterResponder("GET", suite.MakeURL("/compute/os-security-groups", ""), func(req *http.Request) (*http.Response, error) {
		return jsonResponse(req, 404, map[string]any{"itemNotFound": map[string]any{"code": 404}}), nil
	})

	// No security_groups sample, not a zero, and the exporter stays up.
	err := testutil.CollectAndCompare(*suite.Exporter, strings.NewReader(suite.expectedMetrics("security_groups")))
	suite.NoError(err)
}

func (suite *NovaTestSuite) TestWithMaxMicroversion() {
	for _, tc := range []struct {
		current, max, want string
	}{
		{"2.14", "2.87", "2.14"},
		{"2.87", "2.87", "2.87"},
		{"2.88", "2.87", "2.87"},
		{"2.100", "2.87", "2.87"},
		{"2.100", "2.35", "2.35"},
		{"", "2.87", ""},
	} {
		client := &gophercloud.ServiceClient{Microversion: tc.current}
		got := withMaxMicroversion(client, tc.max)
		assert.Equal(suite.T(), tc.want, got.Microversion, fmt.Sprintf("current=%q max=%q", tc.current, tc.max))
		assert.Equal(suite.T(), tc.current, client.Microversion, "the shared client must not change")
		if tc.want == tc.current {
			assert.Same(suite.T(), client, got, "an uncapped client is returned as is")
		}
	}
}

func (suite *NovaTestSuite) TestNovaMetricRemovedAt() {
	for _, tc := range []struct {
		metric, microversion string
		removed              bool
	}{
		{"quota_floating_ips", "2.35", false},
		{"quota_floating_ips", "2.36", true},
		{"quota_security_groups", "2.87", true},
		{"quota_injected_files", "2.56", false},
		{"quota_injected_files", "2.57", true},
		{"quota_cores", "2.100", false},
		{"vcpus_used", "2.100", false},
		{"quota_floating_ips", "", false},
	} {
		_, _, removed := novaMetricRemovedAt(tc.metric, tc.microversion)
		assert.Equal(suite.T(), tc.removed, removed, fmt.Sprintf("%s at %q", tc.metric, tc.microversion))
	}
}
