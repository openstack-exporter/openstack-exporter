package exporters

import (
	"fmt"
	"sync"
	"time"

	"github.com/gophercloud/gophercloud"
	"github.com/gophercloud/gophercloud/openstack/compute/v2/extensions/availabilityzones"
	"github.com/gophercloud/gophercloud/openstack/compute/v2/extensions/extendedserverattributes"
	"github.com/gophercloud/gophercloud/openstack/compute/v2/servers"
)

// ServersFullResyncInterval is how often ListAllServers re-lists every server
// instead of only the ones that changed. It is set from
// --nova-servers-full-resync-interval. A value <= 0 means "always do a full
// listing", which is the behaviour before incremental listing was added.
var ServersFullResyncInterval = time.Hour

// serverChangesOverlap is subtracted from the time of the previous poll when
// asking Nova for changes. It covers clock differences between this exporter
// and nova-api, and servers that changed while the previous request was being
// served. Re-reading a few servers twice is harmless.
const serverChangesOverlap = 2 * time.Minute

// cachedServer holds only the fields the server_status metric needs. Keeping
// the full gophercloud Server (addresses, metadata, links, ...) for every VM
// would use far more memory.
type cachedServer struct {
	ID                 string
	Status             string
	Name               string
	TenantID           string
	UserID             string
	AccessIPv4         string
	AccessIPv6         string
	HostID             string
	HypervisorHostname string
	AvailabilityZone   string
	InstanceName       string
	// FlavorID is the flavor "id" of the server detail (up to microversion 2.46).
	FlavorID string
	// FlavorOriginalName is the flavor "original_name" (microversion 2.47+),
	// resolved to a flavor id with the flavor list when the metric is emitted.
	FlavorOriginalName interface{}
}

// serverStore is the exporter's copy of every Nova server.
//
// Listing every server with servers/detail?all_tenants=true on a large region
// returns tens of MB and ties up a nova-api worker for minutes. After the
// first full listing the store only asks Nova for servers that changed since
// the previous poll (changes-since) and applies them: Nova returns deleted
// servers with status DELETED, which are removed from the store. A full
// listing is repeated every ServersFullResyncInterval, so a change that
// changes-since cannot report (for example a server whose DELETED record was
// purged) is corrected within that time.
type serverStore struct {
	mu           sync.Mutex
	servers      map[string]cachedServer
	synced       bool
	lastFullSync time.Time
	lastPoll     time.Time
}

// serverStores keeps one store per Nova endpoint. The exporter objects are
// created again for every sweep, so the state has to live outside them.
var (
	serverStoresMu sync.Mutex
	serverStores   = map[string]*serverStore{}
)

func serverStoreFor(endpoint string) *serverStore {
	serverStoresMu.Lock()
	defer serverStoresMu.Unlock()
	s, ok := serverStores[endpoint]
	if !ok {
		s = &serverStore{}
		serverStores[endpoint] = s
	}
	return s
}

// refresh brings the store up to date and returns a copy of all servers.
//
// fetch lists servers. With an empty changesSince it must return every
// server; otherwise it must return the servers changed since that time,
// including deleted ones. now is the time of this poll and must be taken
// before fetch is called. On error the store is left unchanged, so the next
// call asks for the same period again.
func (s *serverStore) refresh(fetch func(changesSince string) ([]cachedServer, error), now time.Time, fullEvery time.Duration) (all []cachedServer, full bool, changed int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	full = !s.synced || fullEvery <= 0 || now.Sub(s.lastFullSync) >= fullEvery
	changesSince := ""
	if !full {
		changesSince = s.lastPoll.Add(-serverChangesOverlap).UTC().Format(time.RFC3339)
	}

	listed, err := fetch(changesSince)
	if err != nil {
		return nil, full, 0, err
	}

	if full {
		servers := make(map[string]cachedServer, len(listed))
		for _, sv := range listed {
			if sv.Status != "DELETED" {
				servers[sv.ID] = sv
			}
		}
		s.servers = servers
		s.lastFullSync = now
		s.synced = true
	} else {
		for _, sv := range listed {
			if sv.Status == "DELETED" {
				delete(s.servers, sv.ID)
			} else {
				s.servers[sv.ID] = sv
			}
		}
	}
	s.lastPoll = now

	all = make([]cachedServer, 0, len(s.servers))
	for _, sv := range s.servers {
		all = append(all, sv)
	}
	return all, full, len(listed), nil
}

type serverWithExt struct {
	servers.Server
	availabilityzones.ServerAvailabilityZoneExt
	extendedserverattributes.ServerAttributesExt
}

// fetchServers lists servers of all tenants from Nova. An empty changesSince
// lists every server.
func fetchServers(client *gophercloud.ServiceClient, changesSince string) ([]cachedServer, error) {
	pages, err := servers.List(client, servers.ListOpts{AllTenants: true, ChangesSince: changesSince}).AllPages()
	if err != nil {
		return nil, err
	}

	var listed []serverWithExt
	if err := servers.ExtractServersInto(pages, &listed); err != nil {
		return nil, err
	}

	out := make([]cachedServer, 0, len(listed))
	for _, server := range listed {
		out = append(out, cachedServer{
			ID:                 server.ID,
			Status:             server.Status,
			Name:               server.Name,
			TenantID:           server.TenantID,
			UserID:             server.UserID,
			AccessIPv4:         server.AccessIPv4,
			AccessIPv6:         server.AccessIPv6,
			HostID:             server.HostID,
			HypervisorHostname: server.HypervisorHostname,
			AvailabilityZone:   server.AvailabilityZone,
			InstanceName:       server.InstanceName,
			FlavorID:           fmt.Sprintf("%v", server.Flavor["id"]),
			FlavorOriginalName: server.Flavor["original_name"],
		})
	}
	return out, nil
}
