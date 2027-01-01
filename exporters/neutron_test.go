package exporters

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/jarcoal/httpmock"
	"github.com/openstack-exporter/openstack-exporter/utils"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
)

type NeutronTestSuite struct {
	BaseOpenStackTestSuite
}

var neutronExpectedUp = `
# HELP openstack_neutron_agent_state agent_state
# TYPE openstack_neutron_agent_state gauge
openstack_neutron_agent_state{adminState="up",availability_zone="",hostname="agenthost1",id="04c62b91-b799-48b7-9cd5-2982db6df9c6",service="neutron-openvswitch-agent"} 1
openstack_neutron_agent_state{adminState="up",availability_zone="",hostname="agenthost1",id="2bf84eaf-d869-49cc-8401-cbbca5177e59",service="neutron-lbaasv2-agent"} 1
openstack_neutron_agent_state{adminState="up",availability_zone="",hostname="agenthost1",id="c876c9f7-1058-4b9b-90ed-20fb3f905ec4",service="neutron-metadata-agent"} 1
openstack_neutron_agent_state{adminState="up",availability_zone="nova",hostname="agenthost1",id="840d5d68-5759-4e9e-812f-f3bd19214c7f",service="neutron-dhcp-agent"} 1
openstack_neutron_agent_state{adminState="up",availability_zone="nova",hostname="agenthost1",id="a09b81fc-5a42-46d3-a306-1a5d122a7787",service="neutron-l3-agent"} 1
# HELP openstack_neutron_floating_ip floating_ip
# TYPE openstack_neutron_floating_ip gauge
openstack_neutron_floating_ip{fixed_ip_address="",floating_ip_address="172.24.4.227",floating_network_id="376da547-b977-4cfe-9cba-275c80debf57",id="61cea855-49cb-4846-997d-801b70c71bdd",port_id="",project_id="4969c491a3c74ee4af974e6d800c62de",router_id="",status="DOWN"} 1
openstack_neutron_floating_ip{fixed_ip_address="",floating_ip_address="172.24.4.42",floating_network_id="376da547-b977-4cfe-9cba-275c80debf57",id="898b198e-49f7-47d6-a7e1-53f626a548e6",port_id="",project_id="4969c491a3c74ee4af974e6d800c62de",router_id="0303bf18-2c52-479c-bd68-e0ad712a1639",status="ACTIVE"} 1
openstack_neutron_floating_ip{fixed_ip_address="10.0.0.10",floating_ip_address="172.24.4.227",floating_network_id="1c93472c-4d8a-11ea-92e9-08002759fd91",id="231facca-4d8a-11ea-a143-08002759fd91",port_id="",project_id="0042b7564d8a11eabc2d08002759fd91",router_id="",status="DOWN"} 1
openstack_neutron_floating_ip{fixed_ip_address="10.0.0.3",floating_ip_address="172.24.4.228",floating_network_id="376da547-b977-4cfe-9cba-275c80debf57",id="2f245a7b-796b-4f26-9cf9-9e82d248fda7",port_id="ce705c24-c1ef-408a-bda3-7bbd946164ab",project_id="4969c491a3c74ee4af974e6d800c62de",router_id="d23abc8d-2991-4a55-ba98-2aaea84cc72f",status="ACTIVE"} 1
# HELP openstack_neutron_floating_ips floating_ips
# TYPE openstack_neutron_floating_ips gauge
openstack_neutron_floating_ips 4
# HELP openstack_neutron_floating_ips_associated_not_active floating_ips_associated_not_active
# TYPE openstack_neutron_floating_ips_associated_not_active gauge
openstack_neutron_floating_ips_associated_not_active 1
# HELP openstack_neutron_l3_agent_of_router l3_agent_of_router
# TYPE openstack_neutron_l3_agent_of_router gauge
openstack_neutron_l3_agent_of_router{agent_admin_up="true",agent_alive="true",agent_host="dev-os-ctrl-02",ha_state="",l3_agent_id="ddbf087c-e38f-4a73-bcb3-c38f2a719a03",router_id="9daeb7dd-7e3f-4e44-8c42-c7a0e8c8a42f"} 1
openstack_neutron_l3_agent_of_router{agent_admin_up="true",agent_alive="true",agent_host="dev-os-ctrl-02",ha_state="",l3_agent_id="ddbf087c-e38f-4a73-bcb3-c38f2a719a03",router_id="f8a44de0-fc8e-45df-93c7-f79bf3b01c95"} 1
# HELP openstack_neutron_network network
# TYPE openstack_neutron_network gauge
openstack_neutron_network{id="d32019d3-bc6e-4319-9c1d-6722fc136a22",is_external="false",is_shared="false",mtu="1500",name="net1",provider_network_type="vlan",provider_physical_network="public",provider_segmentation_id="3",status="ACTIVE",subnets="54d6f61d-db07-451c-9ab3-b9609b6b6f0b",tags="tag1,tag2",tenant_id="4fd44f30292945e481c7b8a0c8908869"} 0
openstack_neutron_network{id="db193ab3-96e3-4cb3-8fc5-05f4296d0324",is_external="false",is_shared="false",mtu="1450",name="net2",provider_network_type="local",provider_physical_network="",provider_segmentation_id="",status="ACTIVE",subnets="08eae331-0402-425a-923c-34f7cfe39c1b",tags="tag1,tag2",tenant_id="26a7980765d0414dbc1fc1f88cdb7e6e"} 0
# HELP openstack_neutron_network_ip_availabilities_allocation_pool_total network_ip_availabilities_allocation_pool_total
# TYPE openstack_neutron_network_ip_availabilities_allocation_pool_total gauge
openstack_neutron_network_ip_availabilities_allocation_pool_total{cidr="10.0.0.0/24",ip_version="4",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="private-subnet"} 253
openstack_neutron_network_ip_availabilities_allocation_pool_total{cidr="172.24.4.0/24",ip_version="4",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="public-subnet"} 253
openstack_neutron_network_ip_availabilities_allocation_pool_total{cidr="192.0.2.0/30",ip_version="4",network_id="11111111-1111-1111-1111-111111111111",network_name="internal-net",project_id="abcdef0123456789abcdef0123456789",subnet_name="internal-subnet"} 1
openstack_neutron_network_ip_availabilities_allocation_pool_total{cidr="2001:db8::/64",ip_version="6",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="ipv6-public-subnet"} 1.8446744073709552e+19
openstack_neutron_network_ip_availabilities_allocation_pool_total{cidr="fdbf:ac66:9be8::/64",ip_version="6",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="ipv6-private-subnet"} 1.8446744073709552e+19
# HELP openstack_neutron_network_ip_availabilities_allocation_pool_used network_ip_availabilities_allocation_pool_used
# TYPE openstack_neutron_network_ip_availabilities_allocation_pool_used gauge
openstack_neutron_network_ip_availabilities_allocation_pool_used{cidr="10.0.0.0/24",ip_version="4",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="private-subnet"} 1
openstack_neutron_network_ip_availabilities_allocation_pool_used{cidr="172.24.4.0/24",ip_version="4",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="public-subnet"} 0
openstack_neutron_network_ip_availabilities_allocation_pool_used{cidr="192.0.2.0/30",ip_version="4",network_id="11111111-1111-1111-1111-111111111111",network_name="internal-net",project_id="abcdef0123456789abcdef0123456789",subnet_name="internal-subnet"} 1
openstack_neutron_network_ip_availabilities_allocation_pool_used{cidr="2001:db8::/64",ip_version="6",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="ipv6-public-subnet"} 1
openstack_neutron_network_ip_availabilities_allocation_pool_used{cidr="fdbf:ac66:9be8::/64",ip_version="6",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="ipv6-private-subnet"} 2
# HELP openstack_neutron_network_ip_availabilities_subnet_total network_ip_availabilities_subnet_total
# TYPE openstack_neutron_network_ip_availabilities_subnet_total gauge
openstack_neutron_network_ip_availabilities_subnet_total{cidr="10.0.0.0/24",ip_version="4",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="private-subnet"} 254
openstack_neutron_network_ip_availabilities_subnet_total{cidr="172.24.4.0/24",ip_version="4",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="public-subnet"} 254
openstack_neutron_network_ip_availabilities_subnet_total{cidr="192.0.2.0/30",ip_version="4",network_id="11111111-1111-1111-1111-111111111111",network_name="internal-net",project_id="abcdef0123456789abcdef0123456789",subnet_name="internal-subnet"} 2
openstack_neutron_network_ip_availabilities_subnet_total{cidr="2001:db8::/64",ip_version="6",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="ipv6-public-subnet"} 1.8446744073709552e+19
openstack_neutron_network_ip_availabilities_subnet_total{cidr="fdbf:ac66:9be8::/64",ip_version="6",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="ipv6-private-subnet"} 1.8446744073709552e+19
# HELP openstack_neutron_network_ip_availabilities_subnet_used network_ip_availabilities_subnet_used
# TYPE openstack_neutron_network_ip_availabilities_subnet_used gauge
openstack_neutron_network_ip_availabilities_subnet_used{cidr="10.0.0.0/24",ip_version="4",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="private-subnet"} 2
openstack_neutron_network_ip_availabilities_subnet_used{cidr="172.24.4.0/24",ip_version="4",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="public-subnet"} 1
openstack_neutron_network_ip_availabilities_subnet_used{cidr="192.0.2.0/30",ip_version="4",network_id="11111111-1111-1111-1111-111111111111",network_name="internal-net",project_id="abcdef0123456789abcdef0123456789",subnet_name="internal-subnet"} 2
openstack_neutron_network_ip_availabilities_subnet_used{cidr="2001:db8::/64",ip_version="6",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="ipv6-public-subnet"} 1
openstack_neutron_network_ip_availabilities_subnet_used{cidr="fdbf:ac66:9be8::/64",ip_version="6",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="ipv6-private-subnet"} 2
# HELP openstack_neutron_network_ip_availabilities_total network_ip_availabilities_total
# TYPE openstack_neutron_network_ip_availabilities_total gauge
openstack_neutron_network_ip_availabilities_total{cidr="10.0.0.0/24",ip_version="4",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="private-subnet"} 253
openstack_neutron_network_ip_availabilities_total{cidr="172.24.4.0/24",ip_version="4",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="public-subnet"} 253
openstack_neutron_network_ip_availabilities_total{cidr="192.0.2.0/30",ip_version="4",network_id="11111111-1111-1111-1111-111111111111",network_name="internal-net",project_id="abcdef0123456789abcdef0123456789",subnet_name="internal-subnet"} 1
openstack_neutron_network_ip_availabilities_total{cidr="2001:db8::/64",ip_version="6",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="ipv6-public-subnet"} 1.8446744073709552e+19
openstack_neutron_network_ip_availabilities_total{cidr="fdbf:ac66:9be8::/64",ip_version="6",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="ipv6-private-subnet"} 1.8446744073709552e+19
# HELP openstack_neutron_network_ip_availabilities_used network_ip_availabilities_used
# TYPE openstack_neutron_network_ip_availabilities_used gauge
openstack_neutron_network_ip_availabilities_used{cidr="10.0.0.0/24",ip_version="4",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="private-subnet"} 2
openstack_neutron_network_ip_availabilities_used{cidr="172.24.4.0/24",ip_version="4",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="public-subnet"} 1
openstack_neutron_network_ip_availabilities_used{cidr="192.0.2.0/30",ip_version="4",network_id="11111111-1111-1111-1111-111111111111",network_name="internal-net",project_id="abcdef0123456789abcdef0123456789",subnet_name="internal-subnet"} 2
openstack_neutron_network_ip_availabilities_used{cidr="2001:db8::/64",ip_version="6",network_id="4cf895c9-c3d1-489e-b02e-59b5c8976809",network_name="public",project_id="1a02cc95f1734fcc9d3c753818f03002",subnet_name="ipv6-public-subnet"} 1
openstack_neutron_network_ip_availabilities_used{cidr="fdbf:ac66:9be8::/64",ip_version="6",network_id="6801d9c8-20e6-4b27-945d-62499f00002e",network_name="private",project_id="d56d3b8dd6894a508cf41b96b522328c",subnet_name="ipv6-private-subnet"} 2
# HELP openstack_neutron_networks networks
# TYPE openstack_neutron_networks gauge
openstack_neutron_networks 2
# HELP openstack_neutron_port port
# TYPE openstack_neutron_port gauge
openstack_neutron_port{admin_state_up="true",binding_vif_type="",device_id="9ae135f4-b6e0-4dad-9e91-3c223e385824",device_owner="network:router_gateway",fixed_ips="",mac_address="fa:16:3e:58:42:ed",network_id="70c1db1f-b701-45bd-96e0-a313ee3430b3",status="ACTIVE",uuid="d80b1a3b-4fc1-49f3-952e-1e2ab7081d8b"} 1
openstack_neutron_port{admin_state_up="true",binding_vif_type="",device_id="9ae135f4-b6e0-4dad-9e91-3c223e385824",device_owner="network:router_interface",fixed_ips="10.0.0.1",mac_address="fa:16:3e:bb:3c:e4",network_id="f27aa545-cbdd-4907-b0c6-c9e8b039dcc2",status="ACTIVE",uuid="f71a6703-d6de-4be1-a91a-a570ede1d159"} 1
openstack_neutron_port{admin_state_up="true",binding_vif_type="ovs",device_id="f1cf2214-9f5d-49e2-b79e-276062f3cc25",device_owner="neutron:LOADBALANCERV2",fixed_ips="192.168.36.198,192.168.36.254",mac_address="fa:16:3e:0b:14:fd",network_id="675c54a5-a9f3-4f5e-a0b4-e026b29c217b",status="N/A",uuid="f0b24508-eb48-4530-a38b-c042df147101"} 1
# HELP openstack_neutron_ports ports
# TYPE openstack_neutron_ports gauge
openstack_neutron_ports 3
# HELP openstack_neutron_ports_lb_not_active ports_lb_not_active
# TYPE openstack_neutron_ports_lb_not_active gauge
openstack_neutron_ports_lb_not_active 1
# HELP openstack_neutron_ports_no_ips ports_no_ips
# TYPE openstack_neutron_ports_no_ips gauge
openstack_neutron_ports_no_ips 1
# HELP openstack_neutron_quota_floatingip quota_floatingip
# TYPE openstack_neutron_quota_floatingip gauge
openstack_neutron_quota_floatingip{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_floatingip{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_floatingip{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_floatingip{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_floatingip{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_floatingip{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_floatingip{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_floatingip{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 50
openstack_neutron_quota_floatingip{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_floatingip{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_network quota_network
# TYPE openstack_neutron_quota_network gauge
openstack_neutron_quota_network{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 100
openstack_neutron_quota_network{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_network{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_network{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 100
openstack_neutron_quota_network{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_network{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_network{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 100
openstack_neutron_quota_network{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_network{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_network{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 100
openstack_neutron_quota_network{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_network{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_network{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 100
openstack_neutron_quota_network{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_network{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_network{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 100
openstack_neutron_quota_network{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_network{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_network{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 100
openstack_neutron_quota_network{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_network{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_network{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 100
openstack_neutron_quota_network{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_network{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_port quota_port
# TYPE openstack_neutron_quota_port gauge
openstack_neutron_quota_port{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 100
openstack_neutron_quota_port{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_port{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_port{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 100
openstack_neutron_quota_port{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_port{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_port{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 100
openstack_neutron_quota_port{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_port{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_port{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 100
openstack_neutron_quota_port{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_port{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_port{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 100
openstack_neutron_quota_port{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_port{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_port{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 100
openstack_neutron_quota_port{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_port{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_port{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 100
openstack_neutron_quota_port{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_port{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_port{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 100
openstack_neutron_quota_port{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_port{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_rbac_policy quota_rbac_policy
# TYPE openstack_neutron_quota_rbac_policy gauge
openstack_neutron_quota_rbac_policy{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_rbac_policy{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_rbac_policy{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_rbac_policy{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_rbac_policy{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 10
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_rbac_policy{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_router quota_router
# TYPE openstack_neutron_quota_router gauge
openstack_neutron_quota_router{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 10
openstack_neutron_quota_router{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_router{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_router{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 10
openstack_neutron_quota_router{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_router{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_router{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 10
openstack_neutron_quota_router{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_router{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_router{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 10
openstack_neutron_quota_router{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_router{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_router{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 10
openstack_neutron_quota_router{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_router{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_router{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 10
openstack_neutron_quota_router{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_router{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_router{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 10
openstack_neutron_quota_router{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_router{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_router{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 10
openstack_neutron_quota_router{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_router{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_security_group quota_security_group
# TYPE openstack_neutron_quota_security_group gauge
openstack_neutron_quota_security_group{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 10
openstack_neutron_quota_security_group{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_security_group{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 10
openstack_neutron_quota_security_group{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_security_group{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 10
openstack_neutron_quota_security_group{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_security_group{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 10
openstack_neutron_quota_security_group{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_security_group{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 10
openstack_neutron_quota_security_group{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_security_group{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 10
openstack_neutron_quota_security_group{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_security_group{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 10
openstack_neutron_quota_security_group{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_security_group{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 10
openstack_neutron_quota_security_group{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_security_group{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_security_group_rule quota_security_group_rule
# TYPE openstack_neutron_quota_security_group_rule gauge
openstack_neutron_quota_security_group_rule{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_security_group_rule{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_security_group_rule{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_security_group_rule{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_security_group_rule{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 100
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_security_group_rule{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_subnet quota_subnet
# TYPE openstack_neutron_quota_subnet gauge
openstack_neutron_quota_subnet{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} 100
openstack_neutron_quota_subnet{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_subnet{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} 100
openstack_neutron_quota_subnet{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_subnet{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} 100
openstack_neutron_quota_subnet{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_subnet{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} 100
openstack_neutron_quota_subnet{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_subnet{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} 100
openstack_neutron_quota_subnet{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_subnet{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} 100
openstack_neutron_quota_subnet{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_subnet{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} 100
openstack_neutron_quota_subnet{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_subnet{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} 100
openstack_neutron_quota_subnet{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_subnet{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_quota_subnetpool quota_subnetpool
# TYPE openstack_neutron_quota_subnetpool gauge
openstack_neutron_quota_subnetpool{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="admin",tenant_id="0c4e939acacf4376bdcd1129f1a054ad",type="used"} 0
openstack_neutron_quota_subnetpool{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="alt_demo",tenant_id="fdb8424c4e4f4c0ba32c52e2de3bd80e",type="used"} 0
openstack_neutron_quota_subnetpool{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="demo",tenant_id="0cbd49cbf76d405d9c86562e1d579bd3",type="used"} 0
openstack_neutron_quota_subnetpool{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="invisible_to_admin",tenant_id="5961c443439d4fcebe42643723755e9d",type="used"} 0
openstack_neutron_quota_subnetpool{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="service",tenant_id="3d594eb0f04741069dbbb521635b21c7",type="used"} 0
openstack_neutron_quota_subnetpool{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="swifttenanttest1",tenant_id="43ebde53fc314b1c9ea2b8c5dc744927",type="used"} 0
openstack_neutron_quota_subnetpool{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="swifttenanttest2",tenant_id="2db68fed84324f29bb73130c6c2094fb",type="used"} 0
openstack_neutron_quota_subnetpool{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="limit"} -1
openstack_neutron_quota_subnetpool{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="reserved"} 0
openstack_neutron_quota_subnetpool{tenant="swifttenanttest4",tenant_id="4b1eb781a47440acb8af9850103e537f",type="used"} 0
# HELP openstack_neutron_router router
# TYPE openstack_neutron_router gauge
openstack_neutron_router{admin_state_up="true",external_network_id="78620e54-9ec2-4372-8b07-3ac2d02e0288",id="9daeb7dd-7e3f-4e44-8c42-c7a0e8c8a42f",name="router2",project_id="a2a651cc26974de98c9a1f9aa88eb2e6",status="N/A"} 1
openstack_neutron_router{admin_state_up="true",external_network_id="78620e54-9ec2-4372-8b07-3ac2d02e0288",id="f8a44de0-fc8e-45df-93c7-f79bf3b01c95",name="router1",project_id="a2a651cc26974de98c9a1f9aa88eb2e6",status="ACTIVE"} 1
# HELP openstack_neutron_routers routers
# TYPE openstack_neutron_routers gauge
openstack_neutron_routers 2
# HELP openstack_neutron_routers_not_active routers_not_active
# TYPE openstack_neutron_routers_not_active gauge
openstack_neutron_routers_not_active 1
# HELP openstack_neutron_security_groups security_groups
# TYPE openstack_neutron_security_groups gauge
openstack_neutron_security_groups 1
# HELP openstack_neutron_subnet subnet
# TYPE openstack_neutron_subnet gauge
openstack_neutron_subnet{cidr="10.0.0.0/24",dns_nameservers="",enable_dhcp="true",gateway_ip="10.0.0.1",id="08eae331-0402-425a-923c-34f7cfe39c1b",name="private-subnet",network_id="db193ab3-96e3-4cb3-8fc5-05f4296d0324",tags="tag1,tag2",tenant_id="26a7980765d0414dbc1fc1f88cdb7e6e"} 1
openstack_neutron_subnet{cidr="10.10.0.0/24",dns_nameservers="",enable_dhcp="true",gateway_ip="10.10.0.1",id="12769bb8-6c3c-11ec-8124-002b67875abf",name="pooled-subnet-ipv4",network_id="d32019d3-bc6e-4319-9c1d-6722fc136a22",tags="tag1,tag2",tenant_id="4fd44f30292945e481c7b8a0c8908869"} 1
openstack_neutron_subnet{cidr="192.0.0.0/8",dns_nameservers="",enable_dhcp="true",gateway_ip="192.0.0.1",id="54d6f61d-db07-451c-9ab3-b9609b6b6f0b",name="my_subnet",network_id="d32019d3-bc6e-4319-9c1d-6722fc136a22",tags="tag1,tag2",tenant_id="4fd44f30292945e481c7b8a0c8908869"} 1
openstack_neutron_subnet{cidr="2001:db8::/64",dns_nameservers="",enable_dhcp="true",gateway_ip="2001:db8::1",id="f73defec-6c43-11ec-a08b-002b67875abf",name="pooled-subnet-ipv6",network_id="d32019d3-bc6e-4319-9c1d-6722fc136a22",tags="tag1,tag2",tenant_id="4fd44f30292945e481c7b8a0c8908869"} 1
# HELP openstack_neutron_subnets subnets
# TYPE openstack_neutron_subnets gauge
openstack_neutron_subnets 4
# HELP openstack_neutron_subnets_free subnets_free
# TYPE openstack_neutron_subnets_free gauge
openstack_neutron_subnets_free{ip_version="4",prefix="10.10.0.0/21",prefix_length="24",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 7
openstack_neutron_subnets_free{ip_version="4",prefix="10.10.0.0/21",prefix_length="25",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 14
openstack_neutron_subnets_free{ip_version="4",prefix="10.10.0.0/21",prefix_length="26",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 28
openstack_neutron_subnets_free{ip_version="6",prefix="2001:db8::/63",prefix_length="63",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 0
openstack_neutron_subnets_free{ip_version="6",prefix="2001:db8::/63",prefix_length="64",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 1
openstack_neutron_subnets_free{ip_version="6",prefix="2001:db8::/63",prefix_length="65",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 2
# HELP openstack_neutron_subnets_total subnets_total
# TYPE openstack_neutron_subnets_total gauge
openstack_neutron_subnets_total{ip_version="4",prefix="10.10.0.0/21",prefix_length="24",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 8
openstack_neutron_subnets_total{ip_version="4",prefix="10.10.0.0/21",prefix_length="25",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 16
openstack_neutron_subnets_total{ip_version="4",prefix="10.10.0.0/21",prefix_length="26",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 32
openstack_neutron_subnets_total{ip_version="6",prefix="2001:db8::/63",prefix_length="63",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 1
openstack_neutron_subnets_total{ip_version="6",prefix="2001:db8::/63",prefix_length="64",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 2
openstack_neutron_subnets_total{ip_version="6",prefix="2001:db8::/63",prefix_length="65",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 4
# HELP openstack_neutron_subnets_used subnets_used
# TYPE openstack_neutron_subnets_used gauge
openstack_neutron_subnets_used{ip_version="4",prefix="10.10.0.0/21",prefix_length="24",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 1
openstack_neutron_subnets_used{ip_version="4",prefix="10.10.0.0/21",prefix_length="25",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 0
openstack_neutron_subnets_used{ip_version="4",prefix="10.10.0.0/21",prefix_length="26",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="f49a1319-423a-4ee6-ba54-1d95a4f6cc68",subnet_pool_name="my-subnet-pool-ipv4"} 0
openstack_neutron_subnets_used{ip_version="6",prefix="2001:db8::/63",prefix_length="63",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 0
openstack_neutron_subnets_used{ip_version="6",prefix="2001:db8::/63",prefix_length="64",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 1
openstack_neutron_subnets_used{ip_version="6",prefix="2001:db8::/63",prefix_length="65",project_id="9fadcee8aa7c40cdb2114fff7d569c08",subnet_pool_id="03f761e6-eee0-43fc-a921-8acf64c14988",subnet_pool_name="my-subnet-pool-ipv6"} 0
# HELP openstack_neutron_up up
# TYPE openstack_neutron_up gauge
openstack_neutron_up 1
# HELP openstack_neutron_vpn_endpoint_groups vpn_endpoint_groups
# TYPE openstack_neutron_vpn_endpoint_groups gauge
openstack_neutron_vpn_endpoint_groups 1
# HELP openstack_neutron_vpn_ike_policies vpn_ike_policies
# TYPE openstack_neutron_vpn_ike_policies gauge
openstack_neutron_vpn_ike_policies 1
# HELP openstack_neutron_vpn_ipsec_policies vpn_ipsec_policies
# TYPE openstack_neutron_vpn_ipsec_policies gauge
openstack_neutron_vpn_ipsec_policies 1
# HELP openstack_neutron_vpn_service vpn_service
# TYPE openstack_neutron_vpn_service gauge
openstack_neutron_vpn_service{admin_state_up="true",external_ipv4="",external_ipv6="",flavor_id="",id="5c561d9d-eaea-45f6-ae3e-08d1a7080828",name="vpnservice1",project_id="10039663455a446d8ba2cbb058b0f578",router_id="66e3b16c-8ce5-40fb-bb49-ab6d8dc3f2aa",subnet_id=""} 4
# HELP openstack_neutron_vpn_services vpn_services
# TYPE openstack_neutron_vpn_services gauge
openstack_neutron_vpn_services 1
# HELP openstack_neutron_vpn_siteconnection vpn_siteconnection
# TYPE openstack_neutron_vpn_siteconnection gauge
openstack_neutron_vpn_siteconnection{admin_state_up="true",id="851f280f-5639-4ea3-81aa-e298525ab74b",ike_policy_id="9b00d6b0-6c93-4ca5-9747-b8ade7bb514f",ipsec_policy_id="e6e23d0c-9519-4d52-8ea4-5b1f96d857b1",local_ep_group_id="3e1815dd-e212-43d0-8f13-b494fa553e68",local_id="",name="vpnconnection1",peer_ep_group_id="9ad5a7e0-6dac-41b4-b20d-a7b8645fddf1",peer_id="172.24.4.233",project_id="10039663455a446d8ba2cbb058b0f578",vpn_service_id="5c561d9d-eaea-45f6-ae3e-08d1a7080828"} 4
# HELP openstack_neutron_vpn_siteconnections vpn_siteconnections
# TYPE openstack_neutron_vpn_siteconnections gauge
openstack_neutron_vpn_siteconnections 1
`

func (suite *NeutronTestSuite) TestNeutronExporter() {
	err := testutil.CollectAndCompare(*suite.Exporter, strings.NewReader(neutronExpectedUp))
	assert.NoError(suite.T(), err)
}

func (suite *NeutronTestSuite) TestPortsProjectFilter() {
	exporter := (*suite.Exporter).(*NeutronExporter)
	exporter.TenantID = "selected-project"
	requests := 0
	url := suite.MakeURL("/neutron/v2.0/ports", "")
	httpmock.RegisterResponder("GET", url+"?project_id=selected-project", func(r *http.Request) (*http.Response, error) {
		requests++
		response, err := httpmock.NewJsonResponse(http.StatusOK, map[string]any{
			"ports":       []map[string]string{{"id": "first"}},
			"ports_links": []map[string]string{{"rel": "next", "href": url + "?project_id=selected-project&marker=first"}},
		})
		response.Request = r
		return response, err
	})
	httpmock.RegisterResponder("GET", url+"?project_id=selected-project&marker=first", func(r *http.Request) (*http.Response, error) {
		requests++
		response, err := httpmock.NewJsonResponse(http.StatusOK, map[string]any{
			"ports": []map[string]string{{"id": "second"}},
		})
		response.Request = r
		return response, err
	})
	ch := make(chan prometheus.Metric, 10)
	suite.Require().NoError(ListPorts(context.Background(), &exporter.BaseOpenStackExporter, ch))
	close(ch)
	suite.Equal(2, requests)
	portSamples := 0
	for metric := range ch {
		if metric.Desc() == exporter.Metrics["ports"].Metric {
			var sample dto.Metric
			suite.Require().NoError(metric.Write(&sample))
			suite.Equal(float64(2), sample.GetGauge().GetValue())
		}
		if metric.Desc() == exporter.Metrics["port"].Metric {
			portSamples++
		}
	}
	suite.Equal(2, portSamples)
}

// reinstallNeutronFixturesUnlimited re-registers every fixture without the
// Times(2) cap applied by the base suite so a test can run more than two full
// collections (the IP-availability tests below collect several times).
func (suite *NeutronTestSuite) reinstallNeutronFixturesUnlimited() {
	for path, fixture := range fixtures {
		data, _ := os.ReadFile(suite.FixturePath(fixture))
		response := &http.Response{
			Body: httpmock.NewRespBodyFromBytes(data),
			Header: http.Header{
				"Content-Type":    []string{"application/json"},
				"X-Subject-Token": []string{"1234"},
			},
			StatusCode: 200,
		}
		httpmock.RegisterResponder("GET", suite.MakeURL(path, ""), httpmock.ResponderFromResponse(response))
	}
	tokenData, _ := os.ReadFile(suite.FixturePath("tokens"))
	tokenResponse := &http.Response{
		Body: httpmock.NewRespBodyFromBytes(tokenData),
		Header: http.Header{
			"Content-Type":    []string{"application/json"},
			"X-Subject-Token": []string{"1234"},
		},
		StatusCode: 201,
	}
	httpmock.RegisterResponder("POST", suite.MakeURL("/v3/auth/tokens", "35357"), httpmock.ResponderFromResponse(tokenResponse))
}

// neutronIPAvailabilityDetailMetrics are the four per-subnet / allocation-pool
// metrics sourced from the nested ip_availability_details object. Older Neutron
// omits that object entirely.
var neutronIPAvailabilityDetailMetrics = []string{
	"openstack_neutron_network_ip_availabilities_subnet_total",
	"openstack_neutron_network_ip_availabilities_subnet_used",
	"openstack_neutron_network_ip_availabilities_allocation_pool_total",
	"openstack_neutron_network_ip_availabilities_allocation_pool_used",
}

// neutronIPAvailabilityBaseMetrics are the two legacy metrics that must always
// be emitted regardless of Neutron version.
var neutronIPAvailabilityBaseMetrics = []string{
	"openstack_neutron_network_ip_availabilities_total",
	"openstack_neutron_network_ip_availabilities_used",
}

// TestNeutronIPAvailabilityBackwardsCompat verifies that when Neutron does not
// return the nested ip_availability_details object (older versions), the four
// detail metrics are omitted entirely rather than emitted as zero, while the
// two legacy base metrics are still produced. This test fails if CHANGE 1
// (pointer + nil-guard) is reverted.
func (suite *NeutronTestSuite) TestNeutronIPAvailabilityBackwardsCompat() {
	// Allow more than two full collections without exhausting the Times(2)
	// responders installed by the base suite.
	suite.reinstallNeutronFixturesUnlimited()

	// Override the default responder with the legacy fixture whose subnets lack
	// ip_availability_details.
	suite.SetResponseFromFixture("GET", 200,
		suite.MakeURL("/neutron/v2.0/network-ip-availabilities", ""),
		suite.FixturePath("neutron_network_ip_availabilities_legacy"),
	)

	// The four detail metrics must produce zero samples.
	err := testutil.CollectAndCompare(*suite.Exporter, strings.NewReader(""), neutronIPAvailabilityDetailMetrics...)
	assert.NoError(suite.T(), err)

	// The base metrics must still be present.
	count := testutil.CollectAndCount(*suite.Exporter, neutronIPAvailabilityBaseMetrics...)
	assert.Greater(suite.T(), count, 0, "expected base IP-availability metrics to be present")
}

// TestNeutronIPAvailabilityDisabledMetricGuard verifies that disabling the four
// detail metrics does not panic during collection (disabled metrics are never
// added to exporter.Metrics, so an unguarded emit dereferences a nil pointer).
// This test panics (fails) if CHANGE 2 (per-emit MetricIsDisabled guards) is
// reverted.
func (suite *NeutronTestSuite) TestNeutronIPAvailabilityDisabledMetricGuard() {
	// Allow more than two full collections without exhausting the Times(2)
	// responders installed by the base suite.
	suite.reinstallNeutronFixturesUnlimited()

	disabledMetrics := []string{
		"neutron-network_ip_availabilities_subnet_total",
		"neutron-network_ip_availabilities_subnet_used",
		"neutron-network_ip_availabilities_allocation_pool_total",
		"neutron-network_ip_availabilities_allocation_pool_used",
	}

	novaMetadataMapping := new(utils.LabelMappingFlag)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))
	opts := ExporterOptions{
		Cloud:               cloudName,
		Prefix:              suite.Prefix,
		DisabledMetrics:     disabledMetrics,
		EndpointType:        "public",
		NovaMetadataMapping: novaMetadataMapping,
		DnsConcurrentCount:  10,
		UUIDGenFunc: func() (string, error) {
			return DEFAULT_UUID, nil
		},
	}
	exporter, err := NewExporter("network", opts, logger)
	assert.NoError(suite.T(), err)

	// Collection must not panic even though the detail metrics are disabled,
	// and the disabled detail metrics must be absent (zero samples).
	assert.NotPanics(suite.T(), func() {
		err := testutil.CollectAndCompare(exporter, strings.NewReader(""), neutronIPAvailabilityDetailMetrics...)
		assert.NoError(suite.T(), err)
	})

	// The base metrics must still be present.
	baseCount := testutil.CollectAndCount(exporter, neutronIPAvailabilityBaseMetrics...)
	assert.Greater(suite.T(), baseCount, 0, "expected base IP-availability metrics to be present")
}
