package opusdns

import (
	"bytes"
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/opusdns/opusdns-go-client/models"
)

// DomainForwardsService provides methods for managing domain/URL forwarding.
type DomainForwardsService struct {
	client *Client
}

// ListDomainForwards retrieves all domain forwards with automatic pagination.
func (s *DomainForwardsService) ListDomainForwards(ctx context.Context, opts *models.ListDomainForwardsOptions) ([]models.DomainForward, error) {
	var all []models.DomainForward
	page := 1

	for {
		pageOpts := cloneOptions(opts)
		pageOpts.Page = page
		if pageOpts.PageSize == 0 {
			pageOpts.PageSize = DefaultPageSize
		}

		resp, err := s.ListDomainForwardsPage(ctx, pageOpts)
		if err != nil {
			return nil, err
		}

		all = append(all, resp.Results...)

		if !resp.Pagination.HasNextPage {
			break
		}
		page++
	}

	return all, nil
}

// ListDomainForwardsPage retrieves a single page of domain forwards.
func (s *DomainForwardsService) ListDomainForwardsPage(ctx context.Context, opts *models.ListDomainForwardsOptions) (*models.DomainForwardListResponse, error) {
	path := s.client.http.BuildPath("domain-forwards")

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
		if opts.Search != "" {
			query.Set("search", opts.Search)
		}
	}

	resp, err := s.client.http.Get(ctx, path, query)
	if err != nil {
		return nil, err
	}

	var result models.DomainForwardListResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetDomainForward retrieves a specific domain forward by hostname.
func (s *DomainForwardsService) GetDomainForward(ctx context.Context, hostname string) (*models.DomainForward, error) {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname))

	resp, err := s.client.http.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var domainForward models.DomainForward
	if err := s.client.http.DecodeResponse(resp, &domainForward); err != nil {
		return nil, err
	}

	return &domainForward, nil
}

// CreateDomainForward creates domain forwarding for a hostname.
func (s *DomainForwardsService) CreateDomainForward(ctx context.Context, req *models.DomainForwardCreateRequest) (*models.DomainForward, error) {
	path := s.client.http.BuildPath("domain-forwards")

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var domainForward models.DomainForward
	if err := s.client.http.DecodeResponse(resp, &domainForward); err != nil {
		return nil, err
	}

	return &domainForward, nil
}

// UpdateDomainForwardConfig updates the configuration for a specific protocol.
func (s *DomainForwardsService) UpdateDomainForwardConfig(ctx context.Context, hostname string, protocol models.HttpProtocol, req *models.DomainForwardProtocolSetRequest) (*models.DomainForward, error) {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname), url.PathEscape(string(protocol)))

	resp, err := s.client.http.Put(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var updatedSet models.DomainForwardProtocolSet
	if err := s.client.http.DecodeResponse(resp, &updatedSet); err != nil {
		return nil, err
	}

	return s.GetDomainForward(ctx, hostname)
}

// DeleteDomainForward deletes domain forwarding for a hostname.
func (s *DomainForwardsService) DeleteDomainForward(ctx context.Context, hostname string) error {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname))

	resp, err := s.client.http.Delete(ctx, path)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// DeleteDomainForwardConfig deletes a specific protocol configuration.
func (s *DomainForwardsService) DeleteDomainForwardConfig(ctx context.Context, hostname string, protocol models.HttpProtocol) error {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname), url.PathEscape(string(protocol)))

	resp, err := s.client.http.Delete(ctx, path)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// EnableDomainForward enables a domain forward.
func (s *DomainForwardsService) EnableDomainForward(ctx context.Context, hostname string) error {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname), "enable")

	resp, err := s.client.http.Patch(ctx, path, nil)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// DisableDomainForward disables a domain forward.
func (s *DomainForwardsService) DisableDomainForward(ctx context.Context, hostname string) error {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname), "disable")

	resp, err := s.client.http.Patch(ctx, path, nil)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// GetDomainForwardSet retrieves all redirects for a specific protocol of a hostname.
func (s *DomainForwardsService) GetDomainForwardSet(ctx context.Context, hostname string, protocol models.HttpProtocol) (*models.DomainForwardSetResponse, error) {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname), url.PathEscape(string(protocol)))

	resp, err := s.client.http.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var set models.DomainForwardSetResponse
	if err := s.client.http.DecodeResponse(resp, &set); err != nil {
		return nil, err
	}

	return &set, nil
}

// CreateDomainForwardSet creates a domain forward set for a specific protocol of a hostname.
func (s *DomainForwardsService) CreateDomainForwardSet(ctx context.Context, hostname string, req *models.DomainForwardSetCreateRequest) (*models.DomainForwardSetResponse, error) {
	path := s.client.http.BuildPath("domain-forwards", url.PathEscape(hostname))

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var set models.DomainForwardSetResponse
	if err := s.client.http.DecodeResponse(resp, &set); err != nil {
		return nil, err
	}

	return &set, nil
}

// PatchRedirects applies patch operations to update or remove redirects across
// hostnames and protocols.
func (s *DomainForwardsService) PatchRedirects(ctx context.Context, req *models.DomainForwardPatchOps) error {
	path := s.client.http.BuildPath("domain-forwards")

	resp, err := s.client.http.Patch(ctx, path, req)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// ListDomainForwardsByZone retrieves domain forwards for a specific DNS zone.
func (s *DomainForwardsService) ListDomainForwardsByZone(ctx context.Context, zoneName string) ([]models.DomainForward, error) {
	zoneName = strings.TrimSuffix(zoneName, ".")
	path := s.client.http.BuildPath("dns", url.PathEscape(zoneName), "domain-forwards")

	resp, err := s.client.http.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	// Backwards-compatible fallback in case older API variants still return a raw list.
	if isJSONArray(resp.Body) {
		var result []models.DomainForward
		if err := s.client.http.DecodeResponse(resp, &result); err != nil {
			return nil, err
		}
		return result, nil
	}

	var zone models.DomainForwardZone
	if err := s.client.http.DecodeResponse(resp, &zone); err != nil {
		return nil, err
	}

	return zone.DomainForwards, nil
}

// isJSONArray reports whether body holds a JSON array rather than an object.
func isJSONArray(body []byte) bool {
	body = bytes.TrimLeft(body, " \t\r\n")
	return len(body) > 0 && body[0] == '['
}

// GetMetrics retrieves aggregate domain-forward metrics.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetMetrics sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetMetrics(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardMetrics, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetTimeSeries retrieves visits over time for the matching domain forwards.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetTimeSeries sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetTimeSeries(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardTimeSeriesResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetGeoStats retrieves visits by country for the matching domain forwards.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetGeoStats sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetGeoStats(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardGeoStatsResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetBrowserStats retrieves visits by browser for the matching domain forwards.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetBrowserStats sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetBrowserStats(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardBrowserStatsResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetPlatformStats retrieves visits by platform for the matching domain forwards.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetPlatformStats sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetPlatformStats(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardPlatformStatsResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetReferrerStats retrieves visits by referrer for the matching domain forwards.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetReferrerStats sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetReferrerStats(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardReferrerStatsResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetStatusCodeStats retrieves visits by HTTP status code for the matching domain forwards.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetStatusCodeStats sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetStatusCodeStats(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardStatusCodeStatsResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetUserAgentStats retrieves visits by user agent for the matching domain forwards.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetUserAgentStats sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetUserAgentStats(ctx context.Context, opts *models.DomainForwardMetricsOptions) (*models.DomainForwardUserAgentStatsResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// GetVisitsByKey retrieves visit counts grouped by the requested key.
//
// Deprecated: The API removed /v1/domain-forwards/metrics, so GetVisitsByKey sends
// no request and returns ErrDomainForwardMetricsRemoved. GET
// /v1/domain-forwards/statistics replaces it; the client does not bind it yet.
func (s *DomainForwardsService) GetVisitsByKey(ctx context.Context, opts *models.DomainForwardVisitsByKeyOptions) (*models.DomainForwardVisitsByKeyResponse, error) {
	return nil, ErrDomainForwardMetricsRemoved
}

// ListZonesPage retrieves one page of zones that have domain forwards.
func (s *DomainForwardsService) ListZonesPage(ctx context.Context, opts *models.ListDomainForwardZonesOptions) (*models.DomainForwardZoneListResponse, error) {
	path := s.client.http.BuildPath("dns", "domain-forwards")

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
		if opts.Search != "" {
			query.Set("search", opts.Search)
		}
	}

	resp, err := s.client.http.Get(ctx, path, query)
	if err != nil {
		return nil, err
	}

	var result models.DomainForwardZoneListResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListZones retrieves every zone that has domain forwards, following pagination.
func (s *DomainForwardsService) ListZones(ctx context.Context, opts *models.ListDomainForwardZonesOptions) ([]models.DomainForwardZone, error) {
	var all []models.DomainForwardZone
	page := 1

	for {
		pageOpts := models.ListDomainForwardZonesOptions{}
		if opts != nil {
			pageOpts = *opts
		}
		pageOpts.Page = page
		if pageOpts.PageSize == 0 {
			pageOpts.PageSize = DefaultPageSize
		}

		resp, err := s.ListZonesPage(ctx, &pageOpts)
		if err != nil {
			return nil, err
		}

		all = append(all, resp.Results...)

		if !resp.Pagination.HasNextPage {
			break
		}
		page++
	}

	return all, nil
}
