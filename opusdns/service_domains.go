package opusdns

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/opusdns/opusdns-go-client/models"
)

// DomainsService provides methods for managing domain registrations.
type DomainsService struct {
	client *Client
}

// ListDomains retrieves all domains with automatic pagination.
func (s *DomainsService) ListDomains(ctx context.Context, opts *models.ListDomainsOptions) ([]models.Domain, error) {
	var allDomains []models.Domain
	page := 1

	for {
		pageOpts := cloneOptions(opts)
		pageOpts.Page = page
		if pageOpts.PageSize == 0 {
			pageOpts.PageSize = DefaultPageSize
		}

		resp, err := s.ListDomainsPage(ctx, pageOpts)
		if err != nil {
			return nil, err
		}

		allDomains = append(allDomains, resp.Results...)

		if !resp.Pagination.HasNextPage {
			break
		}
		page++
	}

	return allDomains, nil
}

// ListDomainsPage retrieves a single page of domains.
func (s *DomainsService) ListDomainsPage(ctx context.Context, opts *models.ListDomainsOptions) (*models.DomainListResponse, error) {
	path := s.client.http.BuildPath("domains")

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
		if opts.TLD != "" {
			query.Set("tld", opts.TLD)
		}
		if opts.SLD != "" {
			query.Set("sld", opts.SLD)
		}
		if opts.TransferLock != nil {
			query.Set("transfer_lock", strconv.FormatBool(*opts.TransferLock))
		}
		if opts.IsPremium != nil {
			query.Set("is_premium", strconv.FormatBool(*opts.IsPremium))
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
		if opts.ExpiresAfter != nil {
			query.Set("expires_after", opts.ExpiresAfter.Format(time.RFC3339Nano))
		}
		if opts.ExpiresBefore != nil {
			query.Set("expires_before", opts.ExpiresBefore.Format(time.RFC3339Nano))
		}
		if opts.ExpiresIn30Days != nil {
			query.Set("expires_in_30_days", strconv.FormatBool(*opts.ExpiresIn30Days))
		}
		if opts.ExpiresIn60Days != nil {
			query.Set("expires_in_60_days", strconv.FormatBool(*opts.ExpiresIn60Days))
		}
		if opts.ExpiresIn90Days != nil {
			query.Set("expires_in_90_days", strconv.FormatBool(*opts.ExpiresIn90Days))
		}
		if opts.RegisteredAfter != nil {
			query.Set("registered_after", opts.RegisteredAfter.Format(time.RFC3339Nano))
		}
		if opts.RegisteredBefore != nil {
			query.Set("registered_before", opts.RegisteredBefore.Format(time.RFC3339Nano))
		}
		for _, status := range opts.RegistryStatuses {
			query.Add("registry_statuses", status)
		}
		for _, include := range opts.Include {
			query.Add("include", string(include))
		}
		for _, statusTag := range opts.StatusTags {
			query.Add("status_tags", string(statusTag))
		}
		if opts.StatusTagMode != "" {
			query.Set("status_tag_mode", string(opts.StatusTagMode))
		}
		if opts.ReadOnly != nil {
			query.Set("read_only", strconv.FormatBool(*opts.ReadOnly))
		}
		if opts.TransferredAfter != nil {
			query.Set("transferred_after", opts.TransferredAfter.Format(time.RFC3339Nano))
		}
		if opts.TransferredBefore != nil {
			query.Set("transferred_before", opts.TransferredBefore.Format(time.RFC3339Nano))
		}
		if opts.HasTags != nil {
			query.Set("has_tags", strconv.FormatBool(*opts.HasTags))
		}
		if opts.Nameserver != "" {
			query.Set("nameserver", opts.Nameserver)
		}
		for _, accountType := range opts.AccountTypes {
			query.Add("account_type", string(accountType))
		}
		if opts.AccountTypeMode != "" {
			query.Set("account_type_mode", string(opts.AccountTypeMode))
		}
		for _, registrar := range opts.Registrars {
			query.Add("registrar", string(registrar))
		}
		for _, credentialID := range opts.RegistrarCredentialIDs {
			query.Add("registrar_credential_id", string(credentialID))
		}
	}

	resp, err := s.client.http.Get(ctx, path, query)
	if err != nil {
		return nil, err
	}

	var result models.DomainListResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetDomain retrieves a specific domain by ID or name.
func (s *DomainsService) GetDomain(ctx context.Context, domainRef string) (*models.Domain, error) {
	return s.GetDomainWithOptions(ctx, domainRef, nil)
}

// GetDomainWithOptions retrieves a specific domain by ID or name with optional response expansions.
func (s *DomainsService) GetDomainWithOptions(ctx context.Context, domainRef string, opts *models.GetDomainOptions) (*models.Domain, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef))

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

	var domain models.Domain
	if err := s.client.http.DecodeResponse(resp, &domain); err != nil {
		return nil, err
	}

	return &domain, nil
}

// CreateDomain registers a new domain.
func (s *DomainsService) CreateDomain(ctx context.Context, req *models.DomainCreateRequest) (*models.Domain, error) {
	path := s.client.http.BuildPath("domains")

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var domain models.Domain
	if err := s.client.http.DecodeResponse(resp, &domain); err != nil {
		return nil, err
	}

	return &domain, nil
}

// UpdateDomain updates a domain's configuration.
//
// For a domain held at another registrar, the API may answer 202: that
// registrar has taken the transfer-lock or nameserver change but not finished
// it. The returned Domain then carries only Name, and the request ID of that
// answer is not returned. The outcome is reported as a domain event whose
// EventDetails carry RequestID and Part; until then a further update of the
// domain fails with ErrConflict (ERROR_DOMAIN_UPDATE_PENDING).
func (s *DomainsService) UpdateDomain(ctx context.Context, domainRef string, req *models.DomainUpdateRequest) (*models.Domain, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef))

	resp, err := s.client.http.Patch(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var domain models.Domain
	if err := s.client.http.DecodeResponse(resp, &domain); err != nil {
		return nil, err
	}

	return &domain, nil
}

// DeleteDomain deletes/cancels a domain registration.
func (s *DomainsService) DeleteDomain(ctx context.Context, domainRef string) error {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef))

	resp, err := s.client.http.Delete(ctx, path)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// TransferDomain initiates a domain transfer.
func (s *DomainsService) TransferDomain(ctx context.Context, req *models.DomainTransferRequest) (*models.Domain, error) {
	path := s.client.http.BuildPath("domains", "transfer")

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var domain models.Domain
	if err := s.client.http.DecodeResponse(resp, &domain); err != nil {
		return nil, err
	}

	return &domain, nil
}

// CancelTransfer cancels an in-progress domain transfer and deletes the domain object.
// The domain is referenced by either its ID or its name.
func (s *DomainsService) CancelTransfer(ctx context.Context, domainRef string) error {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "transfer")

	resp, err := s.client.http.Delete(ctx, path)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// RenewDomain renews a domain registration.
//
// For a domain held at another registrar, the API transfers the domain into
// OpusDNS instead and answers before the transfer starts; the result's
// TransferPending reports that case.
//
// req.CurrentExpiryDate must be the domain's current Domain.ExpiresOn; the API
// rejects the renewal when it does not match.
func (s *DomainsService) RenewDomain(ctx context.Context, domainRef string, req *models.DomainRenewRequest) (*models.DomainRenewResult, error) {
	if req == nil {
		return nil, &ValidationError{Field: "request", Message: "a renew request is required"}
	}
	if req.Period.Value < 1 {
		return nil, &ValidationError{Field: "period", Message: "a renewal period of at least 1 is required", Value: req.Period.Value}
	}
	if req.CurrentExpiryDate == nil {
		return nil, &ValidationError{Field: "current_expiry_date", Message: "the domain's current expiry date is required"}
	}

	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "renew")

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var result models.DomainRenewResult
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// RequestDomainAuthCode requests the transfer auth code of a domain. Depending
// on the registry, the code is in the response or is emailed to the registrant;
// the result's Delivery says which.
func (s *DomainsService) RequestDomainAuthCode(ctx context.Context, domainRef string) (*models.DomainAuthCodeResponse, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "auth-code")

	resp, err := s.client.http.Post(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var result models.DomainAuthCodeResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListDomainVerifications retrieves all verification cases of a domain,
// active and closed, newest first, with automatic pagination.
func (s *DomainsService) ListDomainVerifications(ctx context.Context, domainRef string, opts *models.ListDomainVerificationsOptions) ([]models.DomainVerification, error) {
	var all []models.DomainVerification
	page := 1

	for {
		pageOpts := cloneOptions(opts)
		pageOpts.Page = page
		if pageOpts.PageSize == 0 {
			pageOpts.PageSize = DefaultPageSize
		}

		resp, err := s.ListDomainVerificationsPage(ctx, domainRef, pageOpts)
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

// ListDomainVerificationsPage retrieves a single page of a domain's
// verification cases.
func (s *DomainsService) ListDomainVerificationsPage(ctx context.Context, domainRef string, opts *models.ListDomainVerificationsOptions) (*models.DomainVerificationListResponse, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "verifications")

	query := url.Values{}
	if opts != nil {
		if opts.Page > 0 {
			query.Set("page", strconv.Itoa(opts.Page))
		}
		if opts.PageSize > 0 {
			query.Set("page_size", strconv.Itoa(opts.PageSize))
		}
	}

	resp, err := s.client.http.Get(ctx, path, query)
	if err != nil {
		return nil, err
	}

	var result models.DomainVerificationListResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ResendDomainVerification mails the registrant of an open ICANN verification
// case a new link to confirm their email address. The mail covers every open
// ICANN case of that address in the organization and counts as a reminder.
//
// When nothing is sent, the APIError's ErrorCode says why:
//
//   - ERROR_DOMAIN_VERIFICATION_NOT_FOUND (404, ErrNotFound): the domain has
//     no such case.
//   - ERROR_DOMAIN_VERIFICATION_NOT_RESENDABLE (409, ErrConflict): there is
//     nothing to resend. Details["reason"] is "REGISTRY" (a registry case),
//     "CLOSED", "DELEGATED" (the organization confirms its registrants'
//     emails itself) or "CONFIRMED".
//   - ERROR_DOMAIN_VERIFICATION_RESEND_TOO_SOON (429, ErrRateLimited): the
//     address was mailed within the last 15 minutes. RetryAfter says how long
//     to wait; the client waits it out itself only up to RetryWaitMax.
//   - ERROR_DOMAIN_VERIFICATION_BUSY (409, ErrConflict): the registrant's
//     cases are being updated. It carries a Retry-After, so the client
//     retries it on its own and returns it only when retries run out.
func (s *DomainsService) ResendDomainVerification(ctx context.Context, domainRef string, verificationID models.DomainVerificationID) (*models.DomainVerification, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "verifications", url.PathEscape(string(verificationID)), "resend")

	resp, err := s.client.http.Post(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var verification models.DomainVerification
	if err := s.client.http.DecodeResponse(resp, &verification); err != nil {
		return nil, err
	}

	return &verification, nil
}

// RestoreDomain restores a deleted domain from redemption. req may be nil.
func (s *DomainsService) RestoreDomain(ctx context.Context, domainRef string, req *models.DomainRestoreRequest) (*models.DomainRestoreResult, error) {
	if req == nil {
		// The API requires a body, even though all of its fields are optional.
		req = &models.DomainRestoreRequest{}
	}

	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "restore")

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var result models.DomainRestoreResult
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetSummary retrieves a summary of domains.
func (s *DomainsService) GetSummary(ctx context.Context) (*models.DomainSummary, error) {
	path := s.client.http.BuildPath("domains", "summary")

	resp, err := s.client.http.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var summary models.DomainSummary
	if err := s.client.http.DecodeResponse(resp, &summary); err != nil {
		return nil, err
	}

	return &summary, nil
}

// GetDNSSEC retrieves DNSSEC information for a domain.
func (s *DomainsService) GetDNSSEC(ctx context.Context, domainRef string) ([]models.DomainDNSSECDataResponse, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "dnssec")

	resp, err := s.client.http.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var dnssec []models.DomainDNSSECDataResponse
	if err := s.client.http.DecodeResponse(resp, &dnssec); err != nil {
		return nil, err
	}

	return dnssec, nil
}

// PutDNSSEC replaces all DNSSEC data for a domain.
func (s *DomainsService) PutDNSSEC(ctx context.Context, domainRef string, data []models.DomainDNSSECDataCreate) ([]models.DomainDNSSECDataResponse, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "dnssec")

	resp, err := s.client.http.Put(ctx, path, data)
	if err != nil {
		return nil, err
	}

	var result []models.DomainDNSSECDataResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// DeleteDNSSEC removes all DNSSEC data for a domain.
func (s *DomainsService) DeleteDNSSEC(ctx context.Context, domainRef string) error {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "dnssec")

	resp, err := s.client.http.Delete(ctx, path)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// EnableDNSSEC enables DNSSEC for a domain at the registry.
func (s *DomainsService) EnableDNSSEC(ctx context.Context, domainRef string) ([]models.DomainDNSSECDataResponse, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "dnssec", "enable")

	resp, err := s.client.http.Post(ctx, path, nil)
	if err != nil {
		return nil, err
	}

	var result []models.DomainDNSSECDataResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// DisableDNSSEC disables DNSSEC for a domain at the registry.
func (s *DomainsService) DisableDNSSEC(ctx context.Context, domainRef string) error {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "dnssec", "disable")

	resp, err := s.client.http.Post(ctx, path, nil)
	if err != nil {
		return err
	}

	return s.client.http.DecodeResponse(resp, nil)
}

// CheckDomains checks if domains are available for registration (simple check).
func (s *DomainsService) CheckDomains(ctx context.Context, domains []string) (*models.DomainCheckResponse, error) {
	path := s.client.http.BuildPath("domains", "check")

	query := url.Values{}
	for _, domain := range domains {
		query.Add("domains", domain)
	}

	resp, err := s.client.http.Get(ctx, path, query)
	if err != nil {
		return nil, err
	}

	var result models.DomainCheckResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ResolveOutboundTransfer approves or rejects a pending outbound transfer, that
// is a transfer of one of your domains away to another registrar. The domain is
// referenced by either its ID or its name.
func (s *DomainsService) ResolveOutboundTransfer(ctx context.Context, domainRef string, req *models.OutboundTransferRequest) (*models.OutboundTransferResponse, error) {
	path := s.client.http.BuildPath("domains", url.PathEscape(domainRef), "transfer", "outbound")

	resp, err := s.client.http.Post(ctx, path, req)
	if err != nil {
		return nil, err
	}

	var result models.OutboundTransferResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetClaimsNotices retrieves the trademark claims notices for a claims key
// returned by an availability check. A notice must be shown to the registrant,
// who acknowledges it by passing its acceptance hash when registering. The
// API takes one key per request, so the result holds at most one notice.
func (s *DomainsService) GetClaimsNotices(ctx context.Context, claimsKey string) ([]models.ClaimsNotice, error) {
	path := s.client.http.BuildPath("domains", "claims-notices")

	resp, err := s.client.http.Post(ctx, path, &models.ClaimsNoticesRequest{ClaimsKeys: []string{claimsKey}})
	if err != nil {
		return nil, err
	}

	var result models.ClaimsNoticesResponse
	if err := s.client.http.DecodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return result.ClaimsNotices, nil
}
