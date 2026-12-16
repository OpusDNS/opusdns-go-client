package opusdns

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/opusdns/opusdns-go-client/models"
)

// DNSService provides methods for managing DNS zones and records.
type DNSService struct {
	client *Client
}

// ListZones retrieves all DNS zones with automatic pagination.
func (s *DNSService) ListZones(ctx context.Context, opts *models.ListZonesOptions) ([]models.Zone, error) {
	var allZones []models.Zone
	page := 1

	for {
		pageOpts := cloneOptions(opts)
		pageOpts.Page = page
		if pageOpts.PageSize == 0 {
			pageOpts.PageSize = DefaultPageSize
		}

		resp, err := s.ListZonesPage(ctx, pageOpts)
		if err != nil {
			return nil, err
		}

		allZones = append(allZones, resp.Results...)

		if !resp.Pagination.HasNextPage {
			break
		}
		page++
	}

	return allZones, nil
}

// ListZonesPage retrieves a single page of DNS zones.
func (s *DNSService) ListZonesPage(ctx context.Context, opts *models.ListZonesOptions) (*models.ZoneListResponse, error) {
	path := s.client.http.BuildPath("dns")

	query := url.Values{}
	if opts != nil {
		if opts.Page > 0 {
			query.Set("page", strconv.Itoa(opts.Page))
		}
		if opts.PageSize > 0 {
			query.Set("page_size", strconv.Itoa(opts.PageSize))
		}
		if opts.SortBy != "" {
			query.Set("sort_by", string(opts.SortBy))
		}
		if opts.SortOrder != "" {
			query.Set("sort_order", string(opts.SortOrder))
		}
		for _, tagID := range opts.TagIDs {
			query.Add("tag_ids", string(tagID))
		}
		if opts.TagMode != "" {
			query.Set("tag_mode", string(opts.TagMode))
		}
		if opts.Search != "" {
			query.Set("search", opts.Search)
		}
		if opts.Name != "" {
			query.Set("name", opts.Name)
		}
		if opts.Suffix != "" {
			query.Set("suffix", opts.Suffix)
		}
		if opts.DNSSECStatus != "" {
			query.Set("dnssec_status", string(opts.DNSSECStatus))
		}
		if opts.CreatedAfter != nil {
			query.Set("created_after", opts.CreatedAfter.Format(time.RFC3339Nano))
		}
		if opts.CreatedBefore != nil {
			query.Set("created_before", opts.CreatedBefore.Format(time.RFC3339Nano))
		}
		if opts.UpdatedAfter != nil {
			query.Set("updated_after", opts.UpdatedAfter.Format(time.RFC3339Nano))
		}
		if opts.UpdatedBefore != nil {
			query.Set("updated_before", opts.UpdatedBefore.Format(time.RFC3339Nano))
		}
		for _, include := range opts.Include {
			query.Add("include", string(include))
		}
		if opts.VanityNameserverSetID != nil {
			query.Set("vanity_nameserver_set_id", string(*opts.VanityNameserverSetID))
		}
		if opts.HasTags != nil {
			query.Set("has_tags", strconv.FormatBool(*opts.HasTags))
		}
	}

	resp, err := s.client.http.Get(ctx, path, query)
	if err != nil {
		return nil, err
	}

	var result models.ZoneListResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetZone retrieves a specific zone by name.
func (s *DNSService) GetZone(ctx context.Context, name string) (*models.Zone, error) {
	return s.GetZoneWithOptions(ctx, name, nil)
}

// GetZoneWithOptions retrieves a specific zone by name with optional response expansions.
func (s *DNSService) GetZoneWithOptions(ctx context.Context, name string, opts *models.GetZoneOptions) (*models.Zone, error) {
	name = strings.TrimSuffix(name, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(name))

	query := url.Values{}
	if opts != nil {
		for _, include := range opts.Include {
			query.Add("include", string(include))
		}
	}

	resp, err := s.client.http.Get(ctx, path, query)
	if err != nil {
		return nil, err
	}

	var zone models.Zone
	if err := s.client.http.DecodeResponse(resp, &zone); err != nil {
		return nil, err
	}

	return &zone, nil
}

// CreateZone creates a new DNS zone. The API answers with the changeset that
// created the zone, not with the zone itself; call GetZone to read the zone.
// When the zone is created with DNSSEC enabled, check
// DNSChanges.DNSSECRegistryPublish: the zone exists even when publishing the DS
// record to the registry failed.
func (s *DNSService) CreateZone(ctx context.Context, req *models.ZoneCreateRequest) (*models.DNSChanges, error) {
	path := s.client.http.BuildPath("dns")

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var changes models.DNSChanges
	if err := s.client.http.DecodeResponse(resp, &changes); err != nil {
		return nil, err
	}

	return &changes, nil
}

// DeleteZone deletes a DNS zone.
func (s *DNSService) DeleteZone(ctx context.Context, name string) error {
	name = strings.TrimSuffix(name, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(name))

	resp, err := s.client.http.Delete(ctx, path)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// GetSummary retrieves a summary of DNS zones.
func (s *DNSService) GetSummary(ctx context.Context) (*models.ZoneSummary, error) {
	path := s.client.http.BuildPath("dns", "summary")

	resp, err := s.client.http.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var summary models.ZoneSummary
	if err := s.client.http.DecodeResponse(resp, &summary); err != nil {
		return nil, err
	}

	return &summary, nil
}

// PutRRSets replaces all resource record sets for a zone. A nil or empty rrsets deletes
// every user RRset of the zone.
func (s *DNSService) PutRRSets(ctx context.Context, zoneName string, rrsets []models.RRSetCreate) error {
	zoneName = strings.TrimSuffix(zoneName, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(zoneName), "rrsets")
	if rrsets == nil {
		// nil would encode as null, which the API rejects.
		rrsets = []models.RRSetCreate{}
	}

	req := models.RRSetUpdateRequest{RRSets: rrsets}

	resp, err := s.client.http.Put(ctx, path, req)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// PatchRRSets applies multiple RRset operations atomically.
func (s *DNSService) PatchRRSets(ctx context.Context, zoneName string, ops []models.RRSetPatchOp) error {
	zoneName = strings.TrimSuffix(zoneName, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(zoneName), "rrsets")

	req := models.RRSetPatchRequest{Ops: ops}

	resp, err := s.client.http.Patch(ctx, path, req)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// PatchRecords applies multiple record operations atomically.
func (s *DNSService) PatchRecords(ctx context.Context, zoneName string, ops []models.RecordOperation) error {
	zoneName = strings.TrimSuffix(zoneName, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(zoneName), "records")

	// The API's record patch schema has no "protected"; Record.Protected is
	// read-only and is left out of the body.
	req := models.RecordPatchRequest{Ops: make([]models.RecordPatchOperation, len(ops))}
	for i, op := range ops {
		req.Ops[i] = models.RecordPatchOperation{
			Op: op.Op,
			Record: models.RecordPatch{
				Name:  op.Record.Name,
				Type:  op.Record.Type,
				TTL:   op.Record.TTL,
				RData: op.Record.RData,
			},
		}
	}

	resp, err := s.client.http.Patch(ctx, path, req)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// UpsertRecord creates or updates a single DNS record.
func (s *DNSService) UpsertRecord(ctx context.Context, zoneName string, record models.Record) error {
	return s.PatchRecords(ctx, zoneName, []models.RecordOperation{
		{Op: models.RecordOpUpsert, Record: record},
	})
}

// DeleteRecord removes a single DNS record.
func (s *DNSService) DeleteRecord(ctx context.Context, zoneName string, record models.Record) error {
	return s.PatchRecords(ctx, zoneName, []models.RecordOperation{
		{Op: models.RecordOpRemove, Record: record},
	})
}

// EnableDNSSEC enables DNSSEC for a zone.
//
// The zone is signed when the call returns, but the DS record may not be at the
// parent yet: DNSChanges.DNSSECRegistryPublish is DnssecRegistryPublishDeferred
// when the registry submission is still being retried (the API answers 202).
// When a concurrent disable withdrew the DS, the API answers 409 instead.
func (s *DNSService) EnableDNSSEC(ctx context.Context, zoneName string) (*models.DNSChanges, error) {
	zoneName = strings.TrimSuffix(zoneName, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(zoneName), "dnssec", "enable")

	resp, err := s.client.http.Post(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var changes models.DNSChanges
	if err := s.client.http.DecodeResponse(resp, &changes); err != nil {
		return nil, err
	}

	return &changes, nil
}

// SetZoneVanitySet assigns a vanity nameserver set to a zone (branding its apex NS and
// SOA), or clears it when setID is nil (restamping the apex back to system defaults).
func (s *DNSService) SetZoneVanitySet(ctx context.Context, zoneName string, setID *models.VanityNameserverSetID) (*models.Zone, error) {
	zoneName = strings.TrimSuffix(zoneName, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(zoneName), "vanity-set")

	resp, err := s.client.http.Patch(ctx, path, &models.ZoneVanitySetUpdateRequest{VanityNameserverSetID: setID})
	if err != nil {
		return nil, err
	}

	// The endpoint returns {"zone": {...}}.
	var result struct {
		Zone models.Zone `json:"zone"`
	}
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result.Zone, nil
}

// DisableDNSSEC disables DNSSEC for a zone.
func (s *DNSService) DisableDNSSEC(ctx context.Context, zoneName string) (*models.DNSChanges, error) {
	zoneName = strings.TrimSuffix(zoneName, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(zoneName), "dnssec", "disable")

	resp, err := s.client.http.Post(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var changes models.DNSChanges
	if err := s.client.http.DecodeResponse(resp, &changes); err != nil {
		return nil, err
	}

	return &changes, nil
}
