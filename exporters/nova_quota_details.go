package exporters

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/users"
	"github.com/openstack-exporter/openstack-exporter/utils"
	"github.com/prometheus/client_golang/prometheus"
)

func registerNovaDetails(e *BaseOpenStackExporter) {
	if os.Getenv("OS_EXPORTER_QUOTA_DETAILS") == "true" {
		e.AddMetric("server_metadata_items", nil, []string{"tenant_id", "server_id"}, "", nil)
	}
	// Key pairs belong to users, so a project filter cannot safely scope this collector.
	if !e.DisableSlowMetrics && e.TenantID == "" && os.Getenv("OS_EXPORTER_KEYPAIR_USAGE") == "true" {
		e.AddMetric("user_key_pairs", listUserKeyPairs, []string{"user_id"}, "", nil)
	}
}

func listUserKeyPairs(ctx context.Context, e *BaseOpenStackExporter, ch chan<- prometheus.Metric) error {
	if ok, err := utils.IsMicroversionAtLeast(e.ClientV2.Microversion, "2.35"); err != nil || !ok {
		return fmt.Errorf("key pair usage requires compute microversion 2.35 or later")
	}
	identity, err := newIdentityV3ClientV2FromExporter(e, e.ServiceName)
	if err != nil {
		return err
	}
	pages, err := users.List(identity, users.ListOpts{DomainID: e.DomainID}).AllPages(ctx)
	if err != nil {
		return err
	}
	accounts, err := users.ExtractUsers(pages)
	if err != nil {
		return err
	}
	for _, account := range accounts {
		count, err := countKeyPairs(ctx, e.ClientV2, account.ID)
		if err != nil {
			return err
		}
		ch <- prometheus.MustNewConstMetric(e.Metrics["user_key_pairs"].Metric, prometheus.GaugeValue, float64(count), account.ID)
	}
	return nil
}

// Follow Nova's marker on the original endpoint. Only names are needed for paging.
func countKeyPairs(ctx context.Context, client *gophercloud.ServiceClient, userID string) (int, error) {
	params := url.Values{"user_id": {userID}, "limit": {"100"}}
	seen := map[string]bool{}
	total := 0
	for {
		var page struct {
			Pairs []struct {
				Pair struct {
					Name string `json:"name"`
				} `json:"keypair"`
			} `json:"keypairs"`
			Links []struct {
				Rel string `json:"rel"`
			} `json:"keypairs_links"`
		}
		if _, err := client.Get(ctx, client.ServiceURL("os-keypairs")+"?"+params.Encode(), &page, nil); err != nil {
			return 0, err
		}
		if page.Pairs == nil {
			return 0, fmt.Errorf("missing Nova keypairs list")
		}
		total += len(page.Pairs)
		next := false
		for _, link := range page.Links {
			if link.Rel == "next" {
				next = true
			}
		}
		if !next {
			return total, nil
		}
		if len(page.Pairs) == 0 {
			return 0, fmt.Errorf("empty key pair page with next link")
		}
		marker := page.Pairs[len(page.Pairs)-1].Pair.Name
		if marker == "" || seen[marker] {
			return 0, fmt.Errorf("invalid Nova key pair pagination")
		}
		seen[marker] = true
		params.Set("marker", marker)
	}
}
