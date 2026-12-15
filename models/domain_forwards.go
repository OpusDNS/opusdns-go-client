// Package models contains all the data types for the OpusDNS API.
package models

import "time"

// DomainForwardID is a TypeID for domain forwards.
type DomainForwardID = TypeID

// HttpProtocol represents the HTTP protocol type.
type HttpProtocol string

const (
	// HttpProtocolHTTP represents HTTP protocol.
	HttpProtocolHTTP HttpProtocol = "http"

	// HttpProtocolHTTPS represents HTTPS protocol.
	HttpProtocolHTTPS HttpProtocol = "https"
)

// RedirectCode represents the HTTP redirect status code.
type RedirectCode int

const (
	// RedirectCodePermanent performs a 301 permanent redirect.
	RedirectCodePermanent RedirectCode = 301

	// RedirectCodeTemporary performs a 302 temporary redirect.
	RedirectCodeTemporary RedirectCode = 302

	// RedirectCodeTemporaryRedirect performs a 307 Temporary Redirect.
	RedirectCodeTemporaryRedirect RedirectCode = 307

	// RedirectCodePermanentRedirect performs a 308 Permanent Redirect.
	RedirectCodePermanentRedirect RedirectCode = 308
)

// DomainForwardSortField represents fields that can be used for sorting domain forwards.
type DomainForwardSortField string

const (
	DomainForwardSortByHostname  DomainForwardSortField = "hostname"
	DomainForwardSortByEnabled   DomainForwardSortField = "enabled"
	DomainForwardSortByCreatedOn DomainForwardSortField = "created_on"
	DomainForwardSortByUpdatedOn DomainForwardSortField = "updated_on"
)

// DomainForwardZoneSortField represents fields that can be used for sorting domain forward zones.
type DomainForwardZoneSortField string

const (
	DomainForwardZoneSortByName      DomainForwardZoneSortField = "name"
	DomainForwardZoneSortByCreatedOn DomainForwardZoneSortField = "created_on"
	DomainForwardZoneSortByUpdatedOn DomainForwardZoneSortField = "updated_on"

	// DomainForwardZoneSortByHostname is kept as a backwards-compatible alias.
	DomainForwardZoneSortByHostname DomainForwardZoneSortField = DomainForwardZoneSortByName
)

// DomainForward represents a domain forwarding configuration.
type DomainForward struct {
	// DomainForwardID is the unique identifier of the domain forward.
	DomainForwardID TypeID `json:"domain_forward_id"`

	// Hostname is the source hostname (e.g., "www.example.com" or "example.com").
	Hostname string `json:"hostname"`

	// Enabled indicates whether the domain forward is active.
	Enabled bool `json:"enabled"`

	// HTTP contains the HTTP protocol forwarding configuration.
	HTTP *DomainForwardProtocolSet `json:"http,omitempty"`

	// HTTPS contains the HTTPS protocol forwarding configuration.
	HTTPS *DomainForwardProtocolSet `json:"https,omitempty"`

	// CreatedOn is when the domain forward was created.
	CreatedOn time.Time `json:"created_on"`

	// UpdatedOn is when the domain forward was last updated.
	UpdatedOn time.Time `json:"updated_on"`

	// ParkingID is the optional ID of the associated parking configuration.
	ParkingID *TypeID `json:"parking_id,omitempty"`
}

// DomainForwardProtocolSet represents the forwarding configuration for a specific protocol.
type DomainForwardProtocolSet struct {
	// Redirects contains the list of redirect configurations.
	Redirects []HttpRedirect `json:"redirects"`

	// CreatedOn is when the protocol set was created.
	CreatedOn time.Time `json:"created_on"`

	// UpdatedOn is when the protocol set was last updated.
	UpdatedOn time.Time `json:"updated_on"`
}

// HttpRedirect represents a single HTTP redirect configuration.
type HttpRedirect struct {
	// RequestProtocol is the source protocol (http or https).
	RequestProtocol HttpProtocol `json:"request_protocol"`

	// RequestHostname is the source hostname.
	RequestHostname string `json:"request_hostname"`

	// RequestPath is the source path to match.
	RequestPath string `json:"request_path"`

	// RequestSubdomain is the optional subdomain to match.
	RequestSubdomain *string `json:"request_subdomain,omitempty"`

	// TargetProtocol is the destination protocol.
	TargetProtocol HttpProtocol `json:"target_protocol"`

	// TargetHostname is the destination hostname.
	TargetHostname string `json:"target_hostname"`

	// TargetPath is the destination path.
	TargetPath string `json:"target_path"`

	// RedirectCode is the HTTP redirect status code.
	RedirectCode RedirectCode `json:"redirect_code"`

	// Protected indicates whether the redirect is protected.
	Protected *bool `json:"protected,omitempty"`
}

// DomainForwardSetResponse represents a protocol-specific domain forward set.
type DomainForwardSetResponse struct {
	// Hostname is the source hostname.
	Hostname string `json:"hostname"`

	// Protocol is the protocol (http or https) of this set.
	Protocol HttpProtocol `json:"protocol"`

	// Redirects contains the list of redirect configurations.
	Redirects []HttpRedirect `json:"redirects"`

	// CreatedOn is when the set was created.
	CreatedOn time.Time `json:"created_on"`

	// UpdatedOn is when the set was last updated.
	UpdatedOn time.Time `json:"updated_on"`
}

// DomainForwardListResponse represents the paginated response when listing domain forwards.
type DomainForwardListResponse struct {
	// Results contains the list of domain forwards for the current page.
	Results []DomainForward `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// DomainForwardZone represents domain forwards associated with a DNS zone.
type DomainForwardZone struct {
	// ZoneID is the ID of the associated zone.
	ZoneID TypeID `json:"zone_id"`

	// ZoneName is the zone hostname.
	ZoneName string `json:"zone_name"`

	// DomainForwards contains the domain forwards for this zone.
	DomainForwards []DomainForward `json:"domain_forwards"`
}

// DomainForwardZoneListResponse represents the paginated response when listing domain forward zones.
type DomainForwardZoneListResponse struct {
	// Results contains the list of domain forward zones for the current page.
	Results []DomainForwardZone `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// DomainForwardCreateRequest represents a request to create a domain forward.
type DomainForwardCreateRequest struct {
	// Hostname is the source hostname to forward from.
	Hostname string `json:"hostname"`

	// Enabled indicates whether the domain forward should be active.
	Enabled bool `json:"enabled,omitempty"`

	// HTTP contains the HTTP protocol forwarding configuration.
	HTTP *DomainForwardProtocolSetRequest `json:"http,omitempty"`

	// HTTPS contains the HTTPS protocol forwarding configuration.
	HTTPS *DomainForwardProtocolSetRequest `json:"https,omitempty"`
}

// DomainForwardProtocolSetRequest represents the request for a protocol set configuration.
type DomainForwardProtocolSetRequest struct {
	// Redirects contains the list of redirect configurations.
	Redirects []HttpRedirectRequest `json:"redirects"`
}

// HttpRedirectRequest represents a request to create/update an HTTP redirect.
type HttpRedirectRequest struct {
	// RequestPath is the source path to match.
	RequestPath string `json:"request_path"`

	// TargetProtocol is the destination protocol.
	TargetProtocol HttpProtocol `json:"target_protocol"`

	// TargetHostname is the destination hostname.
	TargetHostname string `json:"target_hostname"`

	// TargetPath is the destination path.
	TargetPath string `json:"target_path"`

	// RedirectCode is the HTTP redirect status code.
	RedirectCode RedirectCode `json:"redirect_code"`
}

// WildcardHttpRedirectRequest represents a request for a wildcard HTTP redirect.
type WildcardHttpRedirectRequest struct {
	// RequestPath is the source path pattern to match (supports wildcards).
	RequestPath string `json:"request_path"`

	// RequestSubdomain is the subdomain pattern to match.
	RequestSubdomain string `json:"request_subdomain"`

	// TargetProtocol is the destination protocol.
	TargetProtocol HttpProtocol `json:"target_protocol"`

	// TargetHostname is the destination hostname.
	TargetHostname string `json:"target_hostname"`

	// TargetPath is the destination path.
	TargetPath string `json:"target_path"`

	// RedirectCode is the HTTP redirect status code.
	RedirectCode RedirectCode `json:"redirect_code"`
}

// DomainForwardSetCreateRequest represents a request to create a protocol-specific forward set.
type DomainForwardSetCreateRequest struct {
	// Protocol is the protocol for this forward set.
	Protocol HttpProtocol `json:"protocol"`

	// Redirects contains the list of redirect configurations.
	Redirects []HttpRedirectRequest `json:"redirects"`
}

// DomainForwardSetRequest represents a request to update a protocol-specific forward set.
type DomainForwardSetRequest struct {
	// Redirects contains the list of redirect configurations.
	Redirects []HttpRedirectRequest `json:"redirects"`
}

// PatchOp represents the operation type for patch requests.
type PatchOp string

const (
	// PatchOpUpsert creates or updates a resource.
	PatchOpUpsert PatchOp = "upsert"

	// PatchOpRemove deletes a resource.
	PatchOpRemove PatchOp = "remove"
)

// DomainForwardPatchOp represents a single patch operation for domain forwards.
type DomainForwardPatchOp struct {
	// Op is the operation type.
	Op PatchOp `json:"op"`

	// Redirect is the redirect configuration for the operation.
	Redirect interface{} `json:"redirect"`
}

// DomainForwardPatchOps represents a batch of patch operations for domain forwards.
type DomainForwardPatchOps struct {
	// Ops is the list of patch operations.
	Ops []DomainForwardPatchOp `json:"ops"`
}

// HttpRedirectRemove represents a request to remove an HTTP redirect.
type HttpRedirectRemove struct {
	// RequestProtocol is the source protocol.
	RequestProtocol HttpProtocol `json:"request_protocol"`

	// RequestHostname is the source hostname.
	RequestHostname string `json:"request_hostname"`

	// RequestPath is the source path.
	RequestPath string `json:"request_path"`

	// RequestSubdomain is the optional subdomain.
	RequestSubdomain *string `json:"request_subdomain,omitempty"`
}

// ListDomainForwardsOptions contains options for listing domain forwards.
type ListDomainForwardsOptions struct {
	// Page is the page number to retrieve (1-indexed).
	Page int

	// PageSize is the number of items per page.
	PageSize int

	// SortBy is the field to sort by.
	SortBy DomainForwardSortField

	// SortOrder is the sort direction.
	SortOrder SortOrder

	// Search is an optional search query to filter by hostname.
	Search string

	// Enabled is not sent: the API has no enabled filter for domain forwards,
	// so it used to be ignored and the list contained disabled forwards too.
	// Filter the results on DomainForward.Enabled instead.
	//
	// Deprecated: the API does not support this filter. It has no effect.
	Enabled *bool
}

// ListDomainForwardZonesOptions filters a list of zones with domain forwards.
type ListDomainForwardZonesOptions struct {
	// Page is the page number to retrieve (1-indexed).
	Page int

	// PageSize is the number of zones per page.
	PageSize int

	// SortBy is the field to sort by.
	SortBy DomainForwardZoneSortField

	// SortOrder is the sort direction.
	SortOrder SortOrder

	// Search is an optional search query to filter zones.
	Search string
}
