package exporters

import (
	"context"
	"net/http"
	"strings"

	"github.com/jarcoal/httpmock"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

type NovaTestSuite struct {
	BaseOpenStackTestSuite
}

func (suite *NovaTestSuite) TestSecurityGroupsEndpointNotFound() {
	httpmock.RegisterResponder("GET", suite.MakeURL("/compute/os-security-groups", ""), httpmock.NewStringResponder(http.StatusNotFound, ""))

	exporter := (*suite.Exporter).(*NovaExporter)
	err := ListComputeSecGroups(context.Background(), &exporter.BaseOpenStackExporter, make(chan prometheus.Metric, 1))
	assert.NoError(suite.T(), err)
}

func (suite *NovaTestSuite) TestSecurityGroupsUseMicroversion235() {
	exporter := (*suite.Exporter).(*NovaExporter)
	saved := exporter.ClientV2.Microversion
	defer func() { exporter.ClientV2.Microversion = saved }()

	for _, tc := range []struct{ client, want string }{
		{"2.87", "2.35"},
		{"2.10", "2.10"},
	} {
		exporter.ClientV2.Microversion = tc.client
		var got string
		httpmock.RegisterResponder("GET", suite.MakeURL("/compute/os-security-groups", ""), func(req *http.Request) (*http.Response, error) {
			got = req.Header.Get("X-OpenStack-Nova-API-Version")
			resp, err := httpmock.NewJsonResponse(http.StatusOK, map[string]any{"security_groups": []any{map[string]any{"id": "1"}}})
			resp.Request = req // gophercloud's pager reads the request URL
			return resp, err
		})

		ch := make(chan prometheus.Metric, 1)
		suite.Require().NoError(ListComputeSecGroups(context.Background(), &exporter.BaseOpenStackExporter, ch))
		suite.Equal(tc.want, got)
		suite.Equal(tc.client, exporter.ClientV2.Microversion, "shared client must keep its microversion")
		suite.Len(ch, 1)
	}
}

var novaExpectedUp = `
# HELP openstack_nova_agent_state agent_state
# TYPE openstack_nova_agent_state gauge
openstack_nova_agent_state{adminState="disabled",disabledReason="test1",hostname="host1",id="1",service="nova-scheduler",zone="internal"} 1
openstack_nova_agent_state{adminState="disabled",disabledReason="test2",hostname="host1",id="2",service="nova-compute",zone="nova"} 1
openstack_nova_agent_state{adminState="disabled",disabledReason="test4",hostname="host2",id="4",service="nova-compute",zone="nova"} 0
openstack_nova_agent_state{adminState="enabled",disabledReason="",hostname="host2",id="3",service="nova-scheduler",zone="internal"} 0
# HELP openstack_nova_availability_zones availability_zones
# TYPE openstack_nova_availability_zones gauge
openstack_nova_availability_zones 1
# HELP openstack_nova_current_workload current_workload
# TYPE openstack_nova_current_workload gauge
openstack_nova_current_workload{aggregates="",availability_zone="",hostname="host1"} 0
# HELP openstack_nova_flavor flavor
# TYPE openstack_nova_flavor gauge
openstack_nova_flavor{disk="0",id="1",is_public="true",name="m1.tiny",ram="512",vcpus="1"} 1
openstack_nova_flavor{disk="0",id="2",is_public="true",name="m1.small",ram="2048",vcpus="1"} 1
openstack_nova_flavor{disk="0",id="3",is_public="true",name="m1.medium",ram="4096",vcpus="2"} 1
openstack_nova_flavor{disk="0",id="4",is_public="true",name="m1.large",ram="8192",vcpus="4"} 1
openstack_nova_flavor{disk="0",id="5",is_public="true",name="m1.xlarge",ram="16384",vcpus="8"} 1
openstack_nova_flavor{disk="0",id="6",is_public="true",name="m1.tiny.specs",ram="512",vcpus="1"} 1
openstack_nova_flavor{disk="0",id="7",is_public="true",name="m1.small.description",ram="2048",vcpus="1"} 1
openstack_nova_flavor{disk="0",id="8",is_public="false",name="m1.tiny.private",ram="512",vcpus="1"} 1
openstack_nova_flavor{disk="20",id="9",is_public="true",name="m1.small.disk",ram="2048",vcpus="1"} 1
# HELP openstack_nova_flavor_vcpus flavor_vcpus
# TYPE openstack_nova_flavor_vcpus gauge
openstack_nova_flavor_vcpus{id="1",is_public="true",name="m1.tiny"} 1
openstack_nova_flavor_vcpus{id="2",is_public="true",name="m1.small"} 1
openstack_nova_flavor_vcpus{id="3",is_public="true",name="m1.medium"} 2
openstack_nova_flavor_vcpus{id="4",is_public="true",name="m1.large"} 4
openstack_nova_flavor_vcpus{id="5",is_public="true",name="m1.xlarge"} 8
openstack_nova_flavor_vcpus{id="6",is_public="true",name="m1.tiny.specs"} 1
openstack_nova_flavor_vcpus{id="7",is_public="true",name="m1.small.description"} 1
openstack_nova_flavor_vcpus{id="8",is_public="false",name="m1.tiny.private"} 1
openstack_nova_flavor_vcpus{id="9",is_public="true",name="m1.small.disk"} 1
# HELP openstack_nova_flavor_ram flavor_ram
# TYPE openstack_nova_flavor_ram gauge
openstack_nova_flavor_ram{id="1",is_public="true",name="m1.tiny"} 512
openstack_nova_flavor_ram{id="2",is_public="true",name="m1.small"} 2048
openstack_nova_flavor_ram{id="3",is_public="true",name="m1.medium"} 4096
openstack_nova_flavor_ram{id="4",is_public="true",name="m1.large"} 8192
openstack_nova_flavor_ram{id="5",is_public="true",name="m1.xlarge"} 16384
openstack_nova_flavor_ram{id="6",is_public="true",name="m1.tiny.specs"} 512
openstack_nova_flavor_ram{id="7",is_public="true",name="m1.small.description"} 2048
openstack_nova_flavor_ram{id="8",is_public="false",name="m1.tiny.private"} 512
openstack_nova_flavor_ram{id="9",is_public="true",name="m1.small.disk"} 2048
# HELP openstack_nova_flavor_disk flavor_disk
# TYPE openstack_nova_flavor_disk gauge
openstack_nova_flavor_disk{id="1",is_public="true",name="m1.tiny"} 0
openstack_nova_flavor_disk{id="2",is_public="true",name="m1.small"} 0
openstack_nova_flavor_disk{id="3",is_public="true",name="m1.medium"} 0
openstack_nova_flavor_disk{id="4",is_public="true",name="m1.large"} 0
openstack_nova_flavor_disk{id="5",is_public="true",name="m1.xlarge"} 0
openstack_nova_flavor_disk{id="6",is_public="true",name="m1.tiny.specs"} 0
openstack_nova_flavor_disk{id="7",is_public="true",name="m1.small.description"} 0
openstack_nova_flavor_disk{id="8",is_public="false",name="m1.tiny.private"} 0
openstack_nova_flavor_disk{id="9",is_public="true",name="m1.small.disk"} 20
# HELP openstack_nova_flavors flavors
# TYPE openstack_nova_flavors gauge
openstack_nova_flavors 9
# HELP openstack_nova_free_disk_bytes free_disk_bytes
# TYPE openstack_nova_free_disk_bytes gauge
openstack_nova_free_disk_bytes{aggregates="",availability_zone="",hostname="host1"} 1.103806595072e+12
# HELP openstack_nova_limits_instances_max limits_instances_max
# TYPE openstack_nova_limits_instances_max gauge
openstack_nova_limits_instances_max{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad"} 10
openstack_nova_limits_instances_max{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e"} 10
openstack_nova_limits_instances_max{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3"} 10
openstack_nova_limits_instances_max{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d"} 10
openstack_nova_limits_instances_max{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7"} 10
openstack_nova_limits_instances_max{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927"} 10
openstack_nova_limits_instances_max{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb"} 10
openstack_nova_limits_instances_max{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f"} 10
# HELP openstack_nova_limits_instances_used limits_instances_used
# TYPE openstack_nova_limits_instances_used gauge
openstack_nova_limits_instances_used{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad"} 0
openstack_nova_limits_instances_used{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e"} 0
openstack_nova_limits_instances_used{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3"} 0
openstack_nova_limits_instances_used{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d"} 0
openstack_nova_limits_instances_used{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7"} 0
openstack_nova_limits_instances_used{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927"} 0
openstack_nova_limits_instances_used{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb"} 0
openstack_nova_limits_instances_used{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f"} 0
# HELP openstack_nova_limits_memory_max limits_memory_max
# TYPE openstack_nova_limits_memory_max gauge
openstack_nova_limits_memory_max{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad"} 51200
openstack_nova_limits_memory_max{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e"} 51200
openstack_nova_limits_memory_max{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3"} 51200
openstack_nova_limits_memory_max{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d"} 51200
openstack_nova_limits_memory_max{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7"} 51200
openstack_nova_limits_memory_max{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927"} 51200
openstack_nova_limits_memory_max{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb"} 51200
openstack_nova_limits_memory_max{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f"} 51200
# HELP openstack_nova_limits_memory_used limits_memory_used
# TYPE openstack_nova_limits_memory_used gauge
openstack_nova_limits_memory_used{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad"} 0
openstack_nova_limits_memory_used{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e"} 0
openstack_nova_limits_memory_used{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3"} 0
openstack_nova_limits_memory_used{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d"} 0
openstack_nova_limits_memory_used{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7"} 0
openstack_nova_limits_memory_used{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927"} 0
openstack_nova_limits_memory_used{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb"} 0
openstack_nova_limits_memory_used{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f"} 0
# HELP openstack_nova_limits_vcpus_max limits_vcpus_max
# TYPE openstack_nova_limits_vcpus_max gauge
openstack_nova_limits_vcpus_max{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad"} 20
openstack_nova_limits_vcpus_max{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e"} 20
openstack_nova_limits_vcpus_max{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3"} 20
openstack_nova_limits_vcpus_max{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d"} 20
openstack_nova_limits_vcpus_max{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7"} 20
openstack_nova_limits_vcpus_max{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927"} 20
openstack_nova_limits_vcpus_max{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb"} 20
openstack_nova_limits_vcpus_max{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f"} 20
# HELP openstack_nova_limits_vcpus_used limits_vcpus_used
# TYPE openstack_nova_limits_vcpus_used gauge
openstack_nova_limits_vcpus_used{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad"} 0
openstack_nova_limits_vcpus_used{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e"} 0
openstack_nova_limits_vcpus_used{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3"} 0
openstack_nova_limits_vcpus_used{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d"} 0
openstack_nova_limits_vcpus_used{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7"} 0
openstack_nova_limits_vcpus_used{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927"} 0
openstack_nova_limits_vcpus_used{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb"} 0
openstack_nova_limits_vcpus_used{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f"} 0
# HELP openstack_nova_local_storage_available_bytes local_storage_available_bytes
# TYPE openstack_nova_local_storage_available_bytes gauge
openstack_nova_local_storage_available_bytes{aggregates="",availability_zone="",hostname="host1"} 1.103806595072e+12
# HELP openstack_nova_local_storage_used_bytes local_storage_used_bytes
# TYPE openstack_nova_local_storage_used_bytes gauge
openstack_nova_local_storage_used_bytes{aggregates="",availability_zone="",hostname="host1"} 0
# HELP openstack_nova_memory_available_bytes memory_available_bytes
# TYPE openstack_nova_memory_available_bytes gauge
openstack_nova_memory_available_bytes{aggregates="",availability_zone="",hostname="host1"} 8.589934592e+09
# HELP openstack_nova_memory_used_bytes memory_used_bytes
# TYPE openstack_nova_memory_used_bytes gauge
openstack_nova_memory_used_bytes{aggregates="",availability_zone="",hostname="host1"} 5.36870912e+08
# HELP openstack_nova_quota_cores quota_cores
# TYPE openstack_nova_quota_cores gauge
openstack_nova_quota_cores{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_cores{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 20
openstack_nova_quota_cores{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_cores{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_cores{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 20
openstack_nova_quota_cores{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_cores{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_cores{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 20
openstack_nova_quota_cores{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_cores{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_cores{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 20
openstack_nova_quota_cores{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_cores{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_cores{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 20
openstack_nova_quota_cores{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_cores{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_cores{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 20
openstack_nova_quota_cores{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_cores{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_cores{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 20
openstack_nova_quota_cores{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_cores{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_cores{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 20
openstack_nova_quota_cores{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_fixed_ips quota_fixed_ips
# TYPE openstack_nova_quota_fixed_ips gauge
openstack_nova_quota_fixed_ips{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_fixed_ips{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_fixed_ips{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_fixed_ips{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_fixed_ips{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_fixed_ips{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_fixed_ips{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_fixed_ips{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_fixed_ips{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} -1
openstack_nova_quota_fixed_ips{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_floating_ips quota_floating_ips
# TYPE openstack_nova_quota_floating_ips gauge
openstack_nova_quota_floating_ips{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_floating_ips{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_floating_ips{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_floating_ips{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_floating_ips{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_floating_ips{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_floating_ips{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_floating_ips{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_floating_ips{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} -1
openstack_nova_quota_floating_ips{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_injected_file_content_bytes quota_injected_file_content_bytes
# TYPE openstack_nova_quota_injected_file_content_bytes gauge
openstack_nova_quota_injected_file_content_bytes{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 10240
openstack_nova_quota_injected_file_content_bytes{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_injected_file_path_bytes quota_injected_file_path_bytes
# TYPE openstack_nova_quota_injected_file_path_bytes gauge
openstack_nova_quota_injected_file_path_bytes{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 255
openstack_nova_quota_injected_file_path_bytes{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_injected_files quota_injected_files
# TYPE openstack_nova_quota_injected_files gauge
openstack_nova_quota_injected_files{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 5
openstack_nova_quota_injected_files{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_injected_files{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 5
openstack_nova_quota_injected_files{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_injected_files{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 5
openstack_nova_quota_injected_files{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_injected_files{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 5
openstack_nova_quota_injected_files{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_injected_files{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 5
openstack_nova_quota_injected_files{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_injected_files{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 5
openstack_nova_quota_injected_files{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_injected_files{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 5
openstack_nova_quota_injected_files{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_injected_files{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_injected_files{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 5
openstack_nova_quota_injected_files{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_instances quota_instances
# TYPE openstack_nova_quota_instances gauge
openstack_nova_quota_instances{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_instances{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 10
openstack_nova_quota_instances{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_instances{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_instances{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 10
openstack_nova_quota_instances{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_instances{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_instances{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 10
openstack_nova_quota_instances{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_instances{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_instances{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 10
openstack_nova_quota_instances{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_instances{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_instances{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 10
openstack_nova_quota_instances{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_instances{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_instances{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 10
openstack_nova_quota_instances{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_instances{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_instances{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 10
openstack_nova_quota_instances{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_instances{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_instances{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 10
openstack_nova_quota_instances{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_key_pairs quota_key_pairs
# TYPE openstack_nova_quota_key_pairs gauge
openstack_nova_quota_key_pairs{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_key_pairs{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_key_pairs{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_key_pairs{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_key_pairs{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_key_pairs{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_key_pairs{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_key_pairs{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_key_pairs{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 100
openstack_nova_quota_key_pairs{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_metadata_items quota_metadata_items
# TYPE openstack_nova_quota_metadata_items gauge
openstack_nova_quota_metadata_items{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_metadata_items{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_metadata_items{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_metadata_items{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_metadata_items{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_metadata_items{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_metadata_items{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_metadata_items{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_metadata_items{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 128
openstack_nova_quota_metadata_items{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_ram quota_ram
# TYPE openstack_nova_quota_ram gauge
openstack_nova_quota_ram{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_ram{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 51200
openstack_nova_quota_ram{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_ram{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_ram{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 51200
openstack_nova_quota_ram{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_ram{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_ram{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 51200
openstack_nova_quota_ram{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_ram{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_ram{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 51200
openstack_nova_quota_ram{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_ram{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_ram{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 51200
openstack_nova_quota_ram{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_ram{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_ram{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 51200
openstack_nova_quota_ram{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_ram{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_ram{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 51200
openstack_nova_quota_ram{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_ram{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_ram{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 51200
openstack_nova_quota_ram{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_security_group_rules quota_security_group_rules
# TYPE openstack_nova_quota_security_group_rules gauge
openstack_nova_quota_security_group_rules{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_security_group_rules{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_security_group_rules{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_security_group_rules{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_security_group_rules{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_security_group_rules{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_security_group_rules{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_security_group_rules{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_security_group_rules{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} -1
openstack_nova_quota_security_group_rules{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_security_groups quota_security_groups
# TYPE openstack_nova_quota_security_groups gauge
openstack_nova_quota_security_groups{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} -1
openstack_nova_quota_security_groups{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_security_groups{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} -1
openstack_nova_quota_security_groups{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_security_groups{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} -1
openstack_nova_quota_security_groups{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_security_groups{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} -1
openstack_nova_quota_security_groups{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_security_groups{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} -1
openstack_nova_quota_security_groups{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_security_groups{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} -1
openstack_nova_quota_security_groups{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_security_groups{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} -1
openstack_nova_quota_security_groups{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_security_groups{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_security_groups{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} -1
openstack_nova_quota_security_groups{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_server_group_members quota_server_group_members
# TYPE openstack_nova_quota_server_group_members gauge
openstack_nova_quota_server_group_members{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_server_group_members{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_server_group_members{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_server_group_members{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_server_group_members{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_server_group_members{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_server_group_members{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_server_group_members{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_server_group_members{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 10
openstack_nova_quota_server_group_members{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_quota_server_groups quota_server_groups
# TYPE openstack_nova_quota_server_groups gauge
openstack_nova_quota_server_groups{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 10
openstack_nova_quota_server_groups{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_nova_quota_server_groups{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 10
openstack_nova_quota_server_groups{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_nova_quota_server_groups{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 10
openstack_nova_quota_server_groups{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_nova_quota_server_groups{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 10
openstack_nova_quota_server_groups{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_nova_quota_server_groups{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 10
openstack_nova_quota_server_groups{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_nova_quota_server_groups{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 10
openstack_nova_quota_server_groups{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_nova_quota_server_groups{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 10
openstack_nova_quota_server_groups{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_nova_quota_server_groups{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="in_use"} 0
openstack_nova_quota_server_groups{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 10
openstack_nova_quota_server_groups{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
# HELP openstack_nova_running_vms running_vms
# TYPE openstack_nova_running_vms gauge
openstack_nova_running_vms{aggregates="",availability_zone="nova",hostname="fake-mini",tenant_id="6f70656e737461636b20342065766572"} 1
# HELP openstack_nova_security_groups security_groups
# TYPE openstack_nova_security_groups gauge
openstack_nova_security_groups 1
# HELP openstack_nova_server_local_gb server_local_gb
# TYPE openstack_nova_server_local_gb gauge
openstack_nova_server_local_gb{id="27bb2854-b06a-48f5-ab4e-139817b8b8ff",name="openstack-monitoring-0",tenant_id="110f6313d2d346b4aa90eabe4970b62a"} 10
openstack_nova_server_local_gb{id="2dbdf831-4ffa-485b-8020-216655fb5c7d",name="openstack-monitoring-3",tenant_id="110f6313d2d346b4aa90eabe4970b62a"} 10
openstack_nova_server_local_gb{id="6c773231-6532-447d-b651-9e0d1518b31d",name="openstack-monitoring-1",tenant_id="110f6313d2d346b4aa90eabe4970b62a"} 10
openstack_nova_server_local_gb{id="f99bb4a3-90ff-46fa-b8ec-2ef6ac1f3b7d",name="openstack-monitoring-2-prod-zone",tenant_id="110f6313d2d346b4aa90eabe4970b62a"} 10
# HELP openstack_nova_server_status server_status
# TYPE openstack_nova_server_status gauge
openstack_nova_server_status{address_ipv4="1.2.3.4",address_ipv6="80fe::",availability_zone="nova",flavor_id="1",flavor_name="m1.tiny",host_id="2091634baaccdc4c5a1d57069c833e402921df696b7f970791b12ec6",hypervisor_hostname="fake-mini",id="2ce4c5b3-2866-4972-93ce-77a2ea46a7f9",image_id="70a599e0-31e7-49b7-b260-868f441e862b",instance_libvirt="instance-00000001",name="new-server-test",status="ACTIVE",tenant_id="6f70656e737461636b20342065766572",user_id="fake",uuid="2ce4c5b3-2866-4972-93ce-77a2ea46a7f9"} 0
# HELP openstack_nova_total_vms total_vms
# TYPE openstack_nova_total_vms gauge
openstack_nova_total_vms 1
# HELP openstack_nova_up up
# TYPE openstack_nova_up gauge
openstack_nova_up 1
# HELP openstack_nova_vcpus_available vcpus_available
# TYPE openstack_nova_vcpus_available gauge
openstack_nova_vcpus_available{aggregates="",availability_zone="",hostname="host1"} 4
# HELP openstack_nova_vcpus_used vcpus_used
# TYPE openstack_nova_vcpus_used gauge
openstack_nova_vcpus_used{aggregates="",availability_zone="",hostname="host1"} 0
`

func (suite *NovaTestSuite) TestNovaExporter() {
	err := testutil.CollectAndCompare(*suite.Exporter, strings.NewReader(novaExpectedUp))
	assert.NoError(suite.T(), err)
}

// TestNovaHypervisorsFallbackToVCPUsOnIncompleteTopology verifies that when
// cpu_info is present but has a zero topology field (e.g. cores=0), the
// exporter falls back to hypervisor.VCPUs instead of reporting 0 vCPUs.
//
// This test fails against the original reflect.ValueOf(...).IsZero() implementation
// because a CPUInfo with arch/model/vendor populated is not zero-valued, so the old
// code enters the topology multiplication branch and computes max(1,1)*2*0*2 = 0.
// The corrected per-field check detects cores=0 and falls back to hypervisor.VCPUs.
func (suite *NovaTestSuite) TestNovaHypervisorsFallbackToVCPUsOnIncompleteTopology() {
	response := &http.Response{
		Body: httpmock.NewRespBodyFromBytes([]byte(`{
		"hypervisors": [
			{
				"id": 3,
				"hypervisor_hostname": "host-with-incomplete-topology",
				"state": "up",
				"status": "enabled",
				"hypervisor_type": "fake",
				"hypervisor_version": 1000,
				"host_ip": "1.1.1.1",
				"service": {
					"id": 9,
					"host": "host-with-incomplete-topology",
					"disabled_reason": null
				},
				"vcpus": 8,
				"memory_mb": 8192,
				"local_gb": 1028,
				"vcpus_used": 0,
				"memory_mb_used": 512,
				"local_gb_used": 0,
				"free_ram_mb": 7680,
				"free_disk_gb": 1028,
				"current_workload": 0,
				"running_vms": 0,
				"disk_available_least": 0,
				"cpu_info": {
					"arch": "x86_64",
					"model": "Skylake-Server",
					"vendor": "Intel",
					"topology": {
						"cells": 1,
						"sockets": 2,
						"cores": 0,
						"threads": 2
					}
				}
			}
		]
	}`)),
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
		StatusCode: http.StatusOK,
	}
	httpmock.RegisterResponder("GET", suite.MakeURL("/compute/os-hypervisors/detail", ""), httpmock.ResponderFromResponse(response).Times(2))

	err := testutil.CollectAndCompare(
		*suite.Exporter,
		strings.NewReader(`
# HELP openstack_nova_vcpus_available vcpus_available
# TYPE openstack_nova_vcpus_available gauge
openstack_nova_vcpus_available{aggregates="",availability_zone="",hostname="host-with-incomplete-topology"} 8
`),
		"openstack_nova_vcpus_available",
	)
	assert.NoError(suite.T(), err)
}

func (suite *NovaTestSuite) TestFlavorMapperResolve() {
	mapper := &flavorMapper{
		idByName: map[string]string{"m1.tiny": "1"},
		nameByID: map[string]string{"1": "m1.tiny"},
	}

	tests := []struct {
		name         string
		flavor       map[string]any
		expectedID   string
		expectedName string
	}{
		{"flavor ID up to microversion 2.46", map[string]any{"id": "1"}, "1", "m1.tiny"},
		{"flavor name from microversion 2.47", map[string]any{"original_name": "m1.tiny"}, "1", "m1.tiny"},
		{"flavor ID not in the flavor list", map[string]any{"id": "42"}, "42", ""},
		{"flavor name not in the flavor list", map[string]any{"original_name": "m1.deleted"}, "", "m1.deleted"},
		{"no flavor information", map[string]any{}, "", ""},
	}

	for _, tt := range tests {
		id, name := mapper.Resolve(tt.flavor)
		assert.Equal(suite.T(), tt.expectedID, id, tt.name)
		assert.Equal(suite.T(), tt.expectedName, name, tt.name)
	}
}
