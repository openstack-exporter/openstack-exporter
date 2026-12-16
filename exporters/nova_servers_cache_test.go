package exporters

import (
	"errors"
	"net/http"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/jarcoal/httpmock"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
)

// resetServerStores drops every serverStore so tests do not see each other's
// servers. The stores are package-level state.
func resetServerStores() {
	serverStoresMu.Lock()
	defer serverStoresMu.Unlock()
	serverStores = map[string]*serverStore{}
}

func srv(id, status string) cachedServer {
	return cachedServer{ID: id, Status: status, Name: id}
}

func ids(all []cachedServer) map[string]string {
	out := map[string]string{}
	for _, s := range all {
		out[s.ID] = s.Status
	}
	return out
}

func TestServerStoreFullThenIncremental(t *testing.T) {
	store := &serverStore{}
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

	var gotSince []string
	fetch := func(responses ...[]cachedServer) func(string) ([]cachedServer, error) {
		i := 0
		return func(since string) ([]cachedServer, error) {
			gotSince = append(gotSince, since)
			r := responses[i]
			i++
			return r, nil
		}
	}

	// First poll lists everything (no changes-since). A DELETED entry in a
	// full listing is not kept.
	all, full, changed, err := store.refresh(fetch([]cachedServer{srv("a", "ACTIVE"), srv("b", "ACTIVE"), srv("x", "DELETED")}), t0, time.Hour)
	assert.NoError(t, err)
	assert.True(t, full)
	assert.Equal(t, 3, changed)
	assert.Equal(t, map[string]string{"a": "ACTIVE", "b": "ACTIVE"}, ids(all))
	assert.Equal(t, "", gotSince[0])

	// Second poll lists only changes: a is updated, c is new, b is deleted.
	t1 := t0.Add(5 * time.Minute)
	all, full, changed, err = store.refresh(fetch([]cachedServer{srv("a", "ERROR"), srv("c", "BUILD"), srv("b", "DELETED")}), t1, time.Hour)
	assert.NoError(t, err)
	assert.False(t, full)
	assert.Equal(t, 3, changed)
	assert.Equal(t, map[string]string{"a": "ERROR", "c": "BUILD"}, ids(all))
	// changes-since is the previous poll time minus the overlap.
	assert.Equal(t, t0.Add(-serverChangesOverlap).Format(time.RFC3339), gotSince[1])

	// A poll with nothing changed keeps everything.
	t2 := t1.Add(5 * time.Minute)
	all, full, _, err = store.refresh(fetch(nil), t2, time.Hour)
	assert.NoError(t, err)
	assert.False(t, full)
	assert.Equal(t, map[string]string{"a": "ERROR", "c": "BUILD"}, ids(all))
	assert.Equal(t, t1.Add(-serverChangesOverlap).Format(time.RFC3339), gotSince[2])
}

func TestServerStoreFullResyncDropsStaleServers(t *testing.T) {
	store := &serverStore{}
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

	list := func(s ...cachedServer) func(string) ([]cachedServer, error) {
		return func(string) ([]cachedServer, error) { return s, nil }
	}

	_, _, _, err := store.refresh(list(srv("a", "ACTIVE"), srv("gone", "ACTIVE")), t0, time.Hour)
	assert.NoError(t, err)

	// "gone" was deleted but Nova never reported it as DELETED (for example its
	// record was purged). Before the resync interval it stays.
	all, full, _, _ := store.refresh(list(), t0.Add(59*time.Minute), time.Hour)
	assert.False(t, full)
	assert.Contains(t, ids(all), "gone")

	// At the resync interval a full listing replaces the store.
	all, full, _, err = store.refresh(list(srv("a", "ACTIVE")), t0.Add(time.Hour), time.Hour)
	assert.NoError(t, err)
	assert.True(t, full)
	assert.Equal(t, map[string]string{"a": "ACTIVE"}, ids(all))
}

func TestServerStoreAlwaysFullWhenResyncIsZero(t *testing.T) {
	store := &serverStore{}
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	list := func(string) ([]cachedServer, error) { return []cachedServer{srv("a", "ACTIVE")}, nil }

	for i := 0; i < 3; i++ {
		_, full, _, err := store.refresh(list, t0.Add(time.Duration(i)*time.Minute), 0)
		assert.NoError(t, err)
		assert.True(t, full)
	}
}

func TestServerStoreErrorKeepsStateAndRetriesSamePeriod(t *testing.T) {
	store := &serverStore{}
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

	_, _, _, err := store.refresh(func(string) ([]cachedServer, error) {
		return []cachedServer{srv("a", "ACTIVE")}, nil
	}, t0, time.Hour)
	assert.NoError(t, err)

	// A failed incremental poll returns the error and changes nothing.
	_, _, _, err = store.refresh(func(string) ([]cachedServer, error) {
		return nil, errors.New("nova down")
	}, t0.Add(5*time.Minute), time.Hour)
	assert.Error(t, err)

	// The next poll asks again from the last successful poll, not from the
	// failed one, so no change is missed.
	var since string
	all, _, _, err := store.refresh(func(s string) ([]cachedServer, error) {
		since = s
		return []cachedServer{srv("b", "ACTIVE")}, nil
	}, t0.Add(10*time.Minute), time.Hour)
	assert.NoError(t, err)
	assert.Equal(t, t0.Add(-serverChangesOverlap).Format(time.RFC3339), since)
	assert.Equal(t, map[string]string{"a": "ACTIVE", "b": "ACTIVE"}, ids(all))
}

func TestServerStoreFailedFirstPollStaysUnsynced(t *testing.T) {
	store := &serverStore{}
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)

	_, _, _, err := store.refresh(func(string) ([]cachedServer, error) { return nil, errors.New("nova down") }, t0, time.Hour)
	assert.Error(t, err)

	var since string
	_, full, _, err := store.refresh(func(s string) ([]cachedServer, error) {
		since = s
		return []cachedServer{srv("a", "ACTIVE")}, nil
	}, t0.Add(time.Minute), time.Hour)
	assert.NoError(t, err)
	assert.True(t, full)
	assert.Equal(t, "", since)
}

func TestPortFieldsOpts(t *testing.T) {
	q, err := portFieldsOpts{}.ToPortListQuery()
	assert.NoError(t, err)
	for _, f := range []string{"id", "network_id", "mac_address", "device_owner", "status", "binding%3Avif_type", "admin_state_up", "fixed_ips"} {
		assert.Contains(t, q, "fields="+f)
	}
}

// metricValue returns the gauge value of the first metric whose description
// mentions name, and how many metrics mention it.
func metricValue(metrics []prometheus.Metric, name string) (float64, int) {
	var val float64
	n := 0
	re := regexp.MustCompile(`fqName: "` + name + `"`)
	for _, m := range metrics {
		if !re.MatchString(m.Desc().String()) {
			continue
		}
		var d dto.Metric
		_ = m.Write(&d)
		if n == 0 {
			val = d.GetGauge().GetValue()
		}
		n++
	}
	return val, n
}

func drain(ch chan prometheus.Metric) []prometheus.Metric {
	close(ch)
	var out []prometheus.Metric
	for m := range ch {
		out = append(out, m)
	}
	return out
}

// TestNovaServersIncremental runs ListAllServers twice against the mocked
// API: the first call lists everything, the second asks only for changes and
// sees the only server reported as DELETED.
func (suite *NovaTestSuite) TestNovaServersIncremental() {
	t := suite.T()
	nova := (*suite.Exporter).(*NovaExporter)

	ch := make(chan prometheus.Metric, 100)
	assert.NoError(t, ListAllServers(&nova.BaseOpenStackExporter, ch))
	metrics := drain(ch)
	total, _ := metricValue(metrics, "openstack_nova_total_vms")
	_, statusSeries := metricValue(metrics, "openstack_nova_server_status")
	assert.Equal(t, float64(1), total)
	assert.Equal(t, 1, statusSeries)

	var mu sync.Mutex
	var changesSince string
	httpmock.RegisterRegexpResponder("GET", regexp.MustCompile(`/compute/servers/detail\?.*changes-since=`),
		func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			changesSince = req.URL.Query().Get("changes-since")
			mu.Unlock()
			resp := httpmock.NewStringResponse(200, `{"servers":[{"id":"2ce4c5b3-2866-4972-93ce-77a2ea46a7f9","status":"DELETED","name":"new-server-test"}]}`)
			resp.Header.Set("Content-Type", "application/json")
			resp.Request = req
			return resp, nil
		})

	ch = make(chan prometheus.Metric, 100)
	assert.NoError(t, ListAllServers(&nova.BaseOpenStackExporter, ch))
	metrics = drain(ch)
	total, _ = metricValue(metrics, "openstack_nova_total_vms")
	_, statusSeries = metricValue(metrics, "openstack_nova_server_status")

	mu.Lock()
	defer mu.Unlock()
	assert.NotEmpty(t, changesSince, "second poll must send changes-since")
	assert.Equal(t, float64(0), total)
	assert.Equal(t, 0, statusSeries)
}
