// Package models contains all the data types for the OpusDNS API.
package models

import "time"

// DNSSECStatus represents the DNSSEC status of a zone.
type DNSSECStatus string

const (
	// DNSSECStatusDisabled indicates DNSSEC is not enabled.
	DNSSECStatusDisabled DNSSECStatus = "disabled"

	// DNSSECStatusEnabled indicates DNSSEC is fully enabled.
	DNSSECStatusEnabled DNSSECStatus = "enabled"
)

// RRSetType represents a DNS record type.
type RRSetType string

const (
	RRSetTypeA      RRSetType = "A"
	RRSetTypeAAAA   RRSetType = "AAAA"
	RRSetTypeALIAS  RRSetType = "ALIAS"
	RRSetTypeCAA    RRSetType = "CAA"
	RRSetTypeCERT   RRSetType = "CERT"
	RRSetTypeCNAME  RRSetType = "CNAME"
	RRSetTypeDNSKEY RRSetType = "DNSKEY"
	RRSetTypeDS     RRSetType = "DS"
	RRSetTypeHTTPS  RRSetType = "HTTPS"
	RRSetTypeMX     RRSetType = "MX"
	RRSetTypeNAPTR  RRSetType = "NAPTR"
	RRSetTypeNS     RRSetType = "NS"
	RRSetTypePTR    RRSetType = "PTR"
	RRSetTypeTXT    RRSetType = "TXT"
	RRSetTypeSOA    RRSetType = "SOA"
	RRSetTypeSSHFP  RRSetType = "SSHFP"
	RRSetTypeSRV    RRSetType = "SRV"
	RRSetTypeSVCB   RRSetType = "SVCB"
	RRSetTypeSMIMEA RRSetType = "SMIMEA"
	RRSetTypeTLSA   RRSetType = "TLSA"
	RRSetTypeURI    RRSetType = "URI"
)

// DnsProtectedReason describes why a DNS RRset or record is protected from modification.
type DnsProtectedReason string

const (
	// DnsProtectedReasonSystemManagedSOA indicates a system-managed SOA record.
	DnsProtectedReasonSystemManagedSOA DnsProtectedReason = "SYSTEM_MANAGED_SOA"

	// DnsProtectedReasonSystemManagedNS indicates a system-managed NS record.
	DnsProtectedReasonSystemManagedNS DnsProtectedReason = "SYSTEM_MANAGED_NS"

	// DnsProtectedReasonEmailForward indicates the record is managed by email forwarding.
	DnsProtectedReasonEmailForward DnsProtectedReason = "EMAIL_FORWARD"

	// DnsProtectedReasonWhitelabel indicates the record is managed by whitelabel branding.
	DnsProtectedReasonWhitelabel DnsProtectedReason = "WHITELABEL"

	// DnsProtectedReasonDomainForward indicates the record is managed by domain forwarding.
	DnsProtectedReasonDomainForward DnsProtectedReason = "DOMAIN_FORWARD"

	// DnsProtectedReasonGeneric is a non-specific protection reason.
	DnsProtectedReasonGeneric DnsProtectedReason = "GENERIC"
)

// ZoneSortField represents fields that can be used for sorting zones.
type ZoneSortField string

const (
	ZoneSortByName         ZoneSortField = "name"
	ZoneSortByCreatedOn    ZoneSortField = "created_on"
	ZoneSortByUpdatedOn    ZoneSortField = "updated_on"
	ZoneSortByDNSSECStatus ZoneSortField = "dnssec_status"
)

// Zone represents a DNS zone managed by OpusDNS.
type Zone struct {
	// ZoneID is the unique identifier for the zone.
	ZoneID TypeID `json:"dns_zone_id,omitempty"`

	// Name is the domain name of the zone (e.g., "example.com").
	Name string `json:"name"`

	// DNSSECStatus indicates the DNSSEC status of the zone.
	DNSSECStatus DNSSECStatus `json:"dnssec_status,omitempty"`

	// DomainParts contains the parsed parts of the domain name.
	DomainParts *DomainNameParts `json:"domain_parts,omitempty"`

	// VanityNameserverSetID is the vanity NS set whose apex NS + SOA brand this
	// zone, or nil when the zone uses the system default nameservers.
	VanityNameserverSetID *VanityNameserverSetID `json:"vanity_nameserver_set_id,omitempty"`

	// RRSets contains the resource record sets for this zone.
	// This field is populated when fetching a single zone with records.
	RRSets []RRSet `json:"rrsets,omitempty"`

	// Tags contains tags assigned to this zone when requested via include=tags.
	Tags []TagEnriched `json:"tags,omitempty"`

	// CreatedOn is the timestamp when the zone was created.
	CreatedOn *time.Time `json:"created_on,omitempty"`

	// UpdatedOn is the timestamp when the zone was last updated.
	UpdatedOn *time.Time `json:"updated_on,omitempty"`
}

// ZoneListResponse represents the paginated response when listing zones.
type ZoneListResponse struct {
	// Results contains the list of zones for the current page.
	Results []Zone `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// ZoneSummary represents a summary of DNS zones.
type ZoneSummary struct {
	// TotalZones is the total number of DNS zones.
	TotalZones int `json:"total_zones"`

	// ZonesByDNSSEC is a count of zones grouped by DNSSEC status.
	ZonesByDNSSEC map[DNSSECStatus]int `json:"zones_by_dnssec,omitempty"`
}

// ZoneCreateRequest represents the request body for creating a new zone.
type ZoneCreateRequest struct {
	// Name is the domain name for the new zone (e.g., "example.com").
	Name string `json:"name"`

	// DNSSECStatus is the initial DNSSEC status for the zone.
	DNSSECStatus DNSSECStatus `json:"dnssec_status,omitempty"`

	// RRSets is an optional list of initial resource record sets to create with the zone.
	RRSets []RRSetCreate `json:"rrsets,omitempty"`

	// VanityNameserverSetID optionally brands this zone's apex NS + SOA with the
	// given vanity NS set. When nil, the org's default active set (if any) is
	// used; otherwise the system default nameservers are used.
	VanityNameserverSetID *VanityNameserverSetID `json:"vanity_nameserver_set_id,omitempty"`
}

// RRSet represents a resource record set (multiple records with same name/type).
type RRSet struct {
	// Name is the record name relative to the zone (e.g., "www" or "@" for apex).
	Name string `json:"name"`

	// Type is the DNS record type (A, AAAA, CNAME, etc.).
	Type RRSetType `json:"type"`

	// TTL is the time-to-live in seconds.
	TTL int `json:"ttl"`

	// Records contains the individual record data.
	Records []RecordData `json:"records,omitempty"`

	// Protected indicates whether the RRset is protected from modification.
	Protected bool `json:"protected,omitempty"`

	// ProtectedReason describes why the RRset is protected.
	ProtectedReason *DnsProtectedReason `json:"protected_reason,omitempty"`
}

// RecordData represents the data portion of a DNS record.
type RecordData struct {
	// RData is the record data (e.g., IP address, hostname, etc.).
	RData string `json:"rdata"`

	// Protected indicates if the record is protected from deletion.
	Protected bool `json:"protected,omitempty"`

	// ProtectedReason describes why the record is protected.
	ProtectedReason *DnsProtectedReason `json:"protected_reason,omitempty"`
}

// RecordCreate represents a DNS record for creation.
type RecordCreate struct {
	// RData is the record data (e.g., IP address, hostname, etc.).
	RData string `json:"rdata"`
}

// RRSetCreate represents a resource record set for creation.
type RRSetCreate struct {
	// Name is the record name relative to the zone.
	Name string `json:"name"`

	// Type is the DNS record type.
	Type RRSetType `json:"type"`

	// TTL is the time-to-live in seconds.
	TTL int `json:"ttl"`

	// Records contains the record data values.
	Records []RecordCreate `json:"records"`
}

// Record represents a single DNS record (convenience type).
type Record struct {
	// Name is the record name relative to the zone.
	Name string `json:"name"`

	// Type is the DNS record type.
	Type RRSetType `json:"type"`

	// TTL is the time-to-live in seconds.
	TTL int `json:"ttl"`

	// RData is the record data.
	RData string `json:"rdata"`

	// Protected indicates if the record is protected from deletion. It is
	// read-only: PatchRecords, UpsertRecord and DeleteRecord never send it.
	Protected bool `json:"protected,omitempty"`
}

// RecordPatch is a single record as the API takes it in a record patch
// operation (DnsRrsetWithOneRecordPatch).
type RecordPatch struct {
	// Name is the record name relative to the zone.
	Name string `json:"name"`

	// Type is the DNS record type.
	Type RRSetType `json:"type"`

	// TTL is the time-to-live in seconds.
	TTL int `json:"ttl"`

	// RData is the record data.
	RData string `json:"rdata"`
}

// RecordPatchOperation is one operation of a record patch request as the API
// takes it (DnsRecordPatchOp).
type RecordPatchOperation struct {
	// Op is the operation type ("upsert" or "remove").
	Op RecordPatchOp `json:"op"`

	// Record is the record to operate on.
	Record RecordPatch `json:"record"`
}

// RecordPatchOp represents an operation for patching records.
type RecordPatchOp string

const (
	// RecordOpUpsert creates or updates a record.
	RecordOpUpsert RecordPatchOp = "upsert"

	// RecordOpRemove deletes a record.
	RecordOpRemove RecordPatchOp = "remove"
)

// RecordOperation represents an operation on a DNS record.
type RecordOperation struct {
	// Op is the operation type ("upsert" or "remove").
	Op RecordPatchOp `json:"op"`

	// Record is the record to operate on.
	Record Record `json:"record"`
}

// RecordPatchRequest represents a request to patch records in a zone.
// PatchRecords builds it from RecordOperation values.
type RecordPatchRequest struct {
	// Ops is the list of operations to perform.
	Ops []RecordPatchOperation `json:"ops"`
}

// RRSetPatch represents an RRset used in patch operations.
type RRSetPatch struct {
	// Name is the RRSet name.
	Name string `json:"name"`

	// Type is the RRSet type.
	Type RRSetType `json:"type"`

	// TTL is the time-to-live in seconds.
	TTL int `json:"ttl"`

	// Records contains the record data values.
	Records []RecordCreate `json:"records"`
}

// RRSetPatchOp represents an operation for patching RRSets.
type RRSetPatchOp struct {
	// Op is the operation type.
	Op RecordPatchOp `json:"op"`

	// RRSet is the RRset to upsert or remove.
	RRSet RRSetPatch `json:"rrset"`
}

// RRSetPatchRequest represents a request to patch RRSets in a zone.
type RRSetPatchRequest struct {
	// Ops is the list of operations to perform.
	Ops []RRSetPatchOp `json:"ops"`
}

// RRSetUpdateRequest represents a request to replace all RRSets in a zone.
type RRSetUpdateRequest struct {
	// RRSets is the complete set of RRsets to keep for the zone. Always sent: an empty list
	// deletes every user RRset, and the API refuses a body without the key.
	RRSets []RRSetCreate `json:"rrsets"`
}

// DnssecRegistryPublishOutcome is the fate of the DS/DNSKEY submission to the
// registry that follows signing a zone.
type DnssecRegistryPublishOutcome string

const (
	// DnssecRegistryPublishPublished means the registry accepted the DS data.
	DnssecRegistryPublishPublished DnssecRegistryPublishOutcome = "published"

	// DnssecRegistryPublishDeferred means the zone is signed but the parent holds
	// no DS yet. The registry rejected the submission because the public
	// nameservers did not serve the new keys yet, and a background job retries
	// it. Until then the zone resolves as unsigned.
	DnssecRegistryPublishDeferred DnssecRegistryPublishOutcome = "deferred"

	// DnssecRegistryPublishSkipped means nothing was submitted, for example
	// because there was nothing to submit.
	DnssecRegistryPublishSkipped DnssecRegistryPublishOutcome = "skipped"

	// DnssecRegistryPublishWithdrawn means the zone stopped being signed while
	// the DS was in flight, so the DS was taken back off the parent: the
	// enablement did not take effect and must not be treated as a success.
	DnssecRegistryPublishWithdrawn DnssecRegistryPublishOutcome = "withdrawn"

	// DnssecRegistryPublishFailed means the zone is signed and nothing is working
	// towards a DS at the parent. Only zone creation reports it.
	DnssecRegistryPublishFailed DnssecRegistryPublishOutcome = "failed"
)

// DNSChanges represents the response from operations that modify DNS records.
type DNSChanges struct {
	// ChangesetID is the unique identifier for this changeset.
	ChangesetID string `json:"changeset_id,omitempty"`

	// ZoneName is the name of the zone that was modified.
	ZoneName string `json:"zone_name,omitempty"`

	// NumChanges is the number of changes made.
	NumChanges int `json:"num_changes"`

	// Changes contains the individual changes made.
	Changes []DNSChange `json:"changes,omitempty"`

	// DNSSECRegistryPublish reports what happened to the DS submission to the
	// registry after the zone was signed, when the operation signed it (zone
	// creation with DNSSEC enabled, EnableDNSSEC). It is nil when the response
	// makes no statement about a registry DS submission. Anything other than
	// DnssecRegistryPublishPublished means the parent does not (yet) hold a DS
	// record, so validating resolvers still treat the zone as unsigned.
	DNSSECRegistryPublish *DnssecRegistryPublishOutcome `json:"dnssec_registry_publish,omitempty"`
}

// DnsChangeAction represents the action performed in a single DNS changeset entry.
type DnsChangeAction string

const (
	// DnsChangeActionCreateZone indicates a zone was created.
	DnsChangeActionCreateZone DnsChangeAction = "create_zone"

	// DnsChangeActionDeleteZone indicates a zone was deleted.
	DnsChangeActionDeleteZone DnsChangeAction = "delete_zone"

	// DnsChangeActionCreateRecord indicates a record was created.
	DnsChangeActionCreateRecord DnsChangeAction = "create_record"

	// DnsChangeActionDeleteRecord indicates a record was deleted.
	DnsChangeActionDeleteRecord DnsChangeAction = "delete_record"

	// DnsChangeActionEnableDNSSEC indicates DNSSEC was enabled.
	DnsChangeActionEnableDNSSEC DnsChangeAction = "enable_dnssec"

	// DnsChangeActionDisableDNSSEC indicates DNSSEC was disabled.
	DnsChangeActionDisableDNSSEC DnsChangeAction = "disable_dnssec"
)

// DNSChange represents a single change in a DNS changeset.
type DNSChange struct {
	// Action is the action performed.
	Action DnsChangeAction `json:"action"`

	// RRSetName is the name of the affected RRSet.
	RRSetName string `json:"rrset_name,omitempty"`

	// RRSetType is the type of the affected RRSet.
	RRSetType RRSetType `json:"rrset_type,omitempty"`

	// RecordData is the affected record data.
	RecordData string `json:"record_data,omitempty"`

	// TTL is the TTL of the affected record.
	TTL int `json:"ttl,omitempty"`
}

// DNSSECInfo represents DNSSEC information for a zone.
type DNSSECInfo struct {
	// Status is the current DNSSEC status.
	Status DNSSECStatus `json:"status"`

	// DSRecords contains the DS records for the zone.
	DSRecords []DSRecord `json:"ds_records,omitempty"`

	// DNSKEYRecords contains the DNSKEY records for the zone.
	DNSKEYRecords []DNSKEYRecord `json:"dnskey_records,omitempty"`
}

// DSRecord represents a DNSSEC Delegation Signer record.
type DSRecord struct {
	// KeyTag is the key tag.
	KeyTag int `json:"key_tag"`

	// Algorithm is the DNSSEC algorithm number.
	Algorithm int `json:"algorithm"`

	// DigestType is the digest algorithm type.
	DigestType int `json:"digest_type"`

	// Digest is the digest value.
	Digest string `json:"digest"`
}

// DNSKEYRecord represents a DNSSEC DNSKEY record.
type DNSKEYRecord struct {
	// Flags is the DNSKEY flags.
	Flags int `json:"flags"`

	// Protocol is the protocol value (always 3).
	Protocol int `json:"protocol"`

	// Algorithm is the DNSSEC algorithm number.
	Algorithm int `json:"algorithm"`

	// PublicKey is the base64-encoded public key.
	PublicKey string `json:"public_key"`
}

// ListZonesOptions contains options for listing zones.
type ListZonesOptions struct {
	// Page is the page number to retrieve (1-indexed).
	Page int

	// PageSize is the number of zones per page.
	PageSize int

	// SortBy is the field to sort by.
	SortBy ZoneSortField

	// SortOrder is the sort direction.
	SortOrder SortOrder

	// TagIDs filters by tag IDs. Multiple values are sent as repeated tag_ids params.
	TagIDs []TagID

	// TagMode controls whether any or all tag IDs must match.
	TagMode TagFilterMode

	// Search is an optional search query to filter zones by name.
	Search string

	// Name filters by exact zone name.
	Name string

	// Suffix filters by TLD/suffix (e.g., "com", "io", "co.uk"). It matches at
	// label boundaries only, so "io" does not match "radio.com".
	Suffix string

	// DNSSECStatus filters by DNSSEC status.
	DNSSECStatus DNSSECStatus

	// CreatedAfter filters zones created after this time.
	CreatedAfter *time.Time

	// CreatedBefore filters zones created before this time.
	CreatedBefore *time.Time

	// UpdatedAfter filters zones updated after this time.
	UpdatedAfter *time.Time

	// UpdatedBefore filters zones updated before this time.
	UpdatedBefore *time.Time

	// Include requests additional response data.
	Include []ZoneIncludeField

	// VanityNameserverSetID filters zones using a given vanity nameserver set.
	VanityNameserverSetID *VanityNameserverSetID

	// HasTags filters by whether the zone has any tags.
	HasTags *bool
}

// ZoneIncludeField represents optional zone response expansions.
type ZoneIncludeField string

const (
	// ZoneIncludeTags includes tags assigned to the zone.
	ZoneIncludeTags ZoneIncludeField = "tags"
)

// GetZoneOptions contains options for retrieving a zone.
type GetZoneOptions struct {
	// Include requests additional response data.
	Include []ZoneIncludeField
}
