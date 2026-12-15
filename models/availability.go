// Package models contains all the data types for the OpusDNS API.
package models

// DomainAvailabilityStatus represents the availability status of a domain.
type DomainAvailabilityStatus string

const (
	// AvailabilityStatusAvailable indicates the domain is available for registration.
	AvailabilityStatusAvailable DomainAvailabilityStatus = "available"

	// AvailabilityStatusUnavailable indicates the domain is not available.
	AvailabilityStatusUnavailable DomainAvailabilityStatus = "unavailable"

	// AvailabilityStatusMarketAvailable indicates the domain is available on the aftermarket.
	AvailabilityStatusMarketAvailable DomainAvailabilityStatus = "market_available"

	// AvailabilityStatusTMCHClaim indicates the domain has a trademark claim.
	AvailabilityStatusTMCHClaim DomainAvailabilityStatus = "tmch_claim"

	// AvailabilityStatusError indicates an error occurred during the check.
	AvailabilityStatusError DomainAvailabilityStatus = "error"

	// AvailabilityStatusUnknown indicates the availability could not be determined.
	AvailabilityStatusUnknown DomainAvailabilityStatus = "unknown"
)

// IsAvailable returns true if the domain can be registered.
func (s DomainAvailabilityStatus) IsAvailable() bool {
	return s == AvailabilityStatusAvailable
}

// DomainAvailability represents the availability of a single domain.
type DomainAvailability struct {
	// Domain is the domain name that was checked.
	Domain string `json:"domain"`

	// Status is the availability status.
	Status DomainAvailabilityStatus `json:"status"`

	// Error says why the check failed. It is set when Status is "error".
	Error *DomainAvailabilityError `json:"error,omitempty"`

	// Marketplace names the aftermarket offering the domain, for
	// "market_available" results.
	Marketplace *Marketplace `json:"marketplace,omitempty"`

	// DomainACE is the checked name in its ASCII form.
	DomainACE string `json:"domain_ace"`

	// DomainUnicode is the checked name in Unicode.
	DomainUnicode string `json:"domain_unicode"`

	// IsPremium is true if the name, registered or not, is on its registry's
	// premium list; nil when not known.
	IsPremium *bool `json:"is_premium,omitempty"`
}

// DomainAvailabilityError says why an availability check failed for one
// domain, for example because its TLD is not supported.
type DomainAvailabilityError struct {
	// Type classifies the error: "validation_error" or "check_error". Treat
	// an unknown type as "check_error".
	Type string `json:"type"`

	// Message describes the error; the same sentence as Detail when Detail
	// is set.
	Message string `json:"message"`

	// Title is a short summary of the error type (RFC 9457).
	Title string `json:"title"`

	// Status is the HTTP status code this error would have as a request of
	// its own.
	Status int `json:"status"`

	// Code is the machine-readable validation error code, such as
	// ERROR_DOMAIN_NAME_INVALID; more may be added. Nil for a check_error.
	Code *string `json:"code,omitempty"`

	// Detail is a human-readable explanation of Code.
	Detail *string `json:"detail,omitempty"`

	// Errors lists every fixable problem with the name; only present with
	// ERROR_DOMAIN_NAME_INVALID.
	Errors []DomainValidationIssue `json:"errors,omitempty"`

	// TLD is the TLD the name was validated against, in ASCII (ACE) form,
	// such as "xn--p1ai".
	TLD *string `json:"tld,omitempty"`
}

// DomainValidationIssue is one fixable problem with a domain name.
type DomainValidationIssue struct {
	// Code is the machine-readable problem code, such as
	// ERROR_DOMAIN_CHARACTER_NOT_ALLOWED.
	Code string `json:"code"`

	// Detail is a human-readable explanation of the problem.
	Detail string `json:"detail"`

	// Label is the label the problem is in.
	Label *string `json:"label,omitempty"`

	// Character is the offending character.
	Character *string `json:"character,omitempty"`

	// Codepoint is the Unicode codepoint of Character, such as "U+0062".
	Codepoint *string `json:"codepoint,omitempty"`

	// Position is the 0-based codepoint index of the problem within the
	// label, after UTS 46 mapping.
	Position *int `json:"position,omitempty"`

	// Limit is the length limit that was exceeded.
	Limit *int `json:"limit,omitempty"`
}

// Marketplace is an aftermarket that offers a domain.
type Marketplace struct {
	// Name is the marketplace name (e.g. "fruits").
	Name string `json:"name"`
}

// DomainPrice represents pricing information for a domain.
type DomainPrice struct {
	// RegisterPrice is the registration price.
	RegisterPrice *string `json:"register_price,omitempty"`

	// RenewPrice is the renewal price.
	RenewPrice *string `json:"renew_price,omitempty"`

	// TransferPrice is the transfer price.
	TransferPrice *string `json:"transfer_price,omitempty"`

	// Currency is the currency code (e.g., "EUR", "USD").
	Currency Currency `json:"currency,omitempty"`

	// Period is the registration period in years.
	Period int `json:"period,omitempty"`
}

// AvailabilityCheckRequest represents a request to check domain availability.
type AvailabilityCheckRequest struct {
	// Domains is the list of domains to check.
	Domains []string `json:"domains"`
}

// AvailabilityResponse represents the response from a bulk availability check.
type AvailabilityResponse struct {
	// Results contains the availability results for each domain.
	Results []DomainAvailability `json:"results"`

	// Meta contains metadata about the request.
	Meta AvailabilityMeta `json:"meta"`
}

// AvailabilityMeta contains metadata about an availability check.
type AvailabilityMeta struct {
	// Total is the total number of domains checked.
	Total int `json:"total"`

	// ProcessingTimeMs is the time taken to process the request in milliseconds.
	ProcessingTimeMs int `json:"processing_time_ms"`
}

// DomainCheckResponse represents the response from a domain availability check.
type DomainCheckResponse struct {
	// Results contains the availability results.
	Results []DomainAvailabilityResult `json:"results"`
}

// DomainAvailabilityResult represents a single domain availability result.
type DomainAvailabilityResult struct {
	// Domain is the domain name.
	Domain string `json:"domain"`

	// Available indicates if the domain is available.
	Available bool `json:"available"`

	// Reason provides additional context (if not available).
	Reason *string `json:"reason,omitempty"`

	// Error says why the check failed, if it did.
	Error *DomainAvailabilityError `json:"error,omitempty"`

	// IsPremium indicates if the registry classifies this domain as premium.
	IsPremium *bool `json:"is_premium,omitempty"`

	// ClaimsKey is the trademark claims key returned during a TLD claims phase.
	ClaimsKey *string `json:"claims_key,omitempty"`

	// PremiumPricing contains premium pricing per action (present only when IsPremium is true).
	PremiumPricing *PremiumPricingResponse `json:"premium_pricing,omitempty"`

	// DomainACE is the checked name in its ASCII form.
	DomainACE string `json:"domain_ace"`

	// DomainUnicode is the checked name in Unicode.
	DomainUnicode string `json:"domain_unicode"`
}

// PremiumPricingResponse contains premium pricing per action for a domain.
type PremiumPricingResponse struct {
	// Prices contains the premium prices per action.
	Prices []PremiumPricingAction `json:"prices"`
}

// PremiumPricingAction represents the premium price for a single action.
type PremiumPricingAction struct {
	// Action is the action this price applies to (e.g., create, renew, transfer).
	Action string `json:"action"`

	// Price is the price for the action.
	Price string `json:"price"`

	// Currency is the ISO 4217 currency code.
	Currency string `json:"currency"`
}

// DomainSuggestion represents a suggested domain name (DomainSearchSuggestionWithPrice).
type DomainSuggestion struct {
	// Domain is the suggested domain name.
	Domain string `json:"domain"`

	// Available indicates if the domain is available.
	Available bool `json:"available"`

	// Premium indicates if the domain is a premium domain.
	Premium bool `json:"premium"`

	// Price contains pricing information.
	Price DomainSearchSuggestionPriceData `json:"price"`

	// RenewalPrice contains renewal pricing information if available.
	RenewalPrice *DomainSearchSuggestionPriceData `json:"renewal_price,omitempty"`

	// Marketplace names where the suggestion comes from.
	Marketplace *Marketplace `json:"marketplace,omitempty"`

	// ConnectedAccount is the organization's own registry account (AMS) the
	// domain would be registered on, or nil when OpusDNS registers it.
	ConnectedAccount *DomainAMSAccount `json:"connected_account,omitempty"`

	// Error is set on the exact match of a full domain name query that
	// could not be checked normally. Available is then false, which does
	// not mean the domain is taken.
	Error *DomainAvailabilityError `json:"error,omitempty"`
}

// DomainAMSAccount is an organization's own registry account (AMS), as a
// domain suggestion names it (DomainAmsAccountResponse).
type DomainAMSAccount struct {
	// Type is the account type ("ams").
	Type string `json:"type"`

	// Registry is the registry backend (e.g. "verisign", "denic").
	Registry string `json:"registry"`

	// RegistryAccountID is the organization's registry account.
	RegistryAccountID TypeID `json:"registry_account_id"`
}

// DomainSearchSuggestionPriceData represents pricing information for a domain suggestion.
type DomainSearchSuggestionPriceData struct {
	// Amount is the price amount.
	Amount *string `json:"amount"`

	// Currency is the currency code.
	Currency string `json:"currency"`

	// Period is the registration/renewal period.
	Period DomainPeriod `json:"period"`
}

// DomainSuggestRequest represents a request for domain suggestions.
type DomainSuggestRequest struct {
	// Query is the search query or seed domain.
	Query string `json:"query"`

	// TLDs is an optional list of TLDs to include.
	TLDs []string `json:"tlds,omitempty"`

	// Limit is the maximum number of suggestions to return.
	Limit int `json:"limit,omitempty"`

	// Premium controls whether to include premium domains in the suggestions.
	Premium *bool `json:"premium,omitempty"`
}

// DomainSuggestResponse represents the response from a domain suggestion
// request (DomainSearchResponse).
type DomainSuggestResponse struct {
	// Suggestions contains the suggested domains. The API sends them as
	// "results".
	Suggestions []DomainSuggestion `json:"results"`

	// Meta contains metadata about the request.
	Meta AvailabilityMeta `json:"meta,omitempty"`
}
