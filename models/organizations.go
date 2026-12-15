// Package models contains all the data types for the OpusDNS API.
package models

import "time"

// OrganizationID is a TypeID for organizations.
type OrganizationID = TypeID

// BillingMetadata carries an organization's payment terms.
type BillingMetadata struct {
	// BillingModel is the payment terms for the organization.
	BillingModel *string `json:"billing_model,omitempty"`

	// CreditLimit is the credit limit for the organization.
	CreditLimit *int `json:"credit_limit,omitempty"`

	// CustomerNumber is the customer account number for the organization.
	CustomerNumber *int `json:"customer_number,omitempty"`
}

// BillingMode says whether an organization is billed through its parent or on
// its own account.
type BillingMode string

const (
	// BillingModeConsolidated bills the organization through its parent.
	BillingModeConsolidated BillingMode = "consolidated"

	// BillingModeIndependent bills the organization on its own account.
	BillingModeIndependent BillingMode = "independent"
)

// OrganizationStatus represents the status of an organization.
type OrganizationStatus string

const (
	// OrganizationStatusActive indicates the organization is active.
	OrganizationStatusActive OrganizationStatus = "active"

	// OrganizationStatusInactive indicates the organization is inactive.
	OrganizationStatusInactive OrganizationStatus = "inactive"
)

// OrganizationSortField represents fields that can be used for sorting organizations.
type OrganizationSortField string

const (
	OrganizationSortByCreatedOn   OrganizationSortField = "created_on"
	OrganizationSortByName        OrganizationSortField = "name"
	OrganizationSortByCountryCode OrganizationSortField = "country_code"
)

// Organization represents an organization (account) in OpusDNS.
type Organization struct {
	// OrganizationID is the unique identifier for the organization.
	OrganizationID OrganizationID `json:"organization_id,omitempty"`

	// Name is the organization name.
	Name string `json:"name"`

	// ParentOrganizationID is the ID of the parent organization.
	ParentOrganizationID *OrganizationID `json:"parent_organization_id,omitempty"`

	// KeycloakOrganizationID is the Keycloak organization ID.
	KeycloakOrganizationID *string `json:"keycloak_organization_id,omitempty"`

	// Status is the status of the organization.
	Status OrganizationStatus `json:"status,omitempty"`

	// Address1 is the first line of the organization's address.
	Address1 *string `json:"address_1,omitempty"`

	// Address2 is the second line of the organization's address.
	Address2 *string `json:"address_2,omitempty"`

	// City is the city of the organization's address.
	City *string `json:"city,omitempty"`

	// State is the state or province of the organization's address.
	State *string `json:"state,omitempty"`

	// PostalCode is the postal code of the organization's address.
	PostalCode *string `json:"postal_code,omitempty"`

	// CountryCode is the ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"country_code,omitempty"`

	// BusinessNumber is the government issued business identifier.
	BusinessNumber *string `json:"business_number,omitempty"`

	// TaxID is the tax ID of the organization.
	TaxID *string `json:"tax_id,omitempty"`

	// TaxIDType is the type of tax ID.
	TaxIDType *string `json:"tax_id_type,omitempty"`

	// TaxRate is the tax rate for the organization.
	//
	// Deprecated: It has no effect on billing, and the API no longer returns
	// it, so it is always nil. The tax charged on a transaction is that
	// transaction's TaxRate.
	TaxRate *string `json:"tax_rate,omitempty"`

	// Currency is the currency used by the organization.
	Currency *Currency `json:"currency,omitempty"`

	// DefaultLocale is the default locale for the organization.
	DefaultLocale *string `json:"default_locale,omitempty"`

	// BillingMode says whether the organization is billed through its parent
	// or on its own account. Only present on organization detail responses.
	BillingMode *BillingMode `json:"billing_mode,omitempty"`

	// AccountBalance is the organization's wallet balance. Only present on
	// organization detail responses.
	AccountBalance *string `json:"account_balance,omitempty"`

	// BillingMetadata carries the organization's payment terms. Only present
	// on organization detail responses.
	BillingMetadata *BillingMetadata `json:"billing_metadata,omitempty"`

	// Attributes contains organization attributes.
	Attributes []OrganizationAttribute `json:"attributes,omitempty"`

	// Users contains the users belonging to this organization.
	Users []User `json:"users,omitempty"`

	// CustomFields are the custom fields that apply to the organization's
	// domains, its own and its ancestors', in the order of the custom fields
	// list (priority, key, id). Only present on organization detail
	// responses.
	CustomFields []CustomField `json:"custom_fields,omitempty"`

	// CreatedOn is when the organization was created.
	CreatedOn *time.Time `json:"created_on,omitempty"`

	// DeletedOn is when the organization was deleted.
	DeletedOn *time.Time `json:"deleted_on,omitempty"`
}

// OrganizationAttribute represents a custom attribute for an organization.
type OrganizationAttribute struct {
	// OrganizationAttributeID is the unique identifier for the attribute.
	OrganizationAttributeID int `json:"organization_attribute_id"`

	// Key is the attribute key.
	Key string `json:"key"`

	// Value is the attribute value.
	Value interface{} `json:"value,omitempty"`

	// Private indicates if the attribute is private and not visible to users.
	//
	// Deprecated: The API does not return private attributes and does not send
	// this field, so it is always false.
	Private bool `json:"private,omitempty"`

	// Protected indicates if the attribute is protected and cannot be modified by users.
	Protected bool `json:"protected,omitempty"`

	// CreatedOn is when the attribute was created.
	CreatedOn *time.Time `json:"created_on,omitempty"`

	// UpdatedOn is when the attribute was last updated.
	UpdatedOn *time.Time `json:"updated_on,omitempty"`
}

// OrganizationListResponse represents the paginated response when listing organizations.
type OrganizationListResponse struct {
	// Results contains the list of organizations for the current page.
	Results []Organization `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// ListOrganizationsOptions contains options for listing organizations.
type ListOrganizationsOptions struct {
	Page        int
	PageSize    int
	SortBy      OrganizationSortField
	SortOrder   SortOrder
	Search      string
	CountryCode string
}

// OrganizationCreateRequest represents a request to create an organization.
type OrganizationCreateRequest struct {
	// Name is the organization name.
	Name string `json:"name"`

	// ParentOrganizationID is the optional parent organization ID.
	// The public API derives this from the authenticated caller when omitted.
	ParentOrganizationID *OrganizationID `json:"parent_organization_id,omitempty"`

	// Address1 is the first line of the organization's address.
	Address1 *string `json:"address_1,omitempty"`

	// Address2 is the second line of the organization's address.
	Address2 *string `json:"address_2,omitempty"`

	// City is the city of the organization's address.
	City *string `json:"city,omitempty"`

	// State is the state or province of the organization's address.
	State *string `json:"state,omitempty"`

	// PostalCode is the postal code of the organization's address.
	PostalCode *string `json:"postal_code,omitempty"`

	// CountryCode is the ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"country_code,omitempty"`

	// BusinessNumber is the government issued business identifier.
	BusinessNumber *string `json:"business_number,omitempty"`

	// TaxID is the tax ID of the organization.
	TaxID *string `json:"tax_id,omitempty"`

	// TaxIDType is the type of tax ID.
	TaxIDType *string `json:"tax_id_type,omitempty"`

	// TaxRate is the tax rate for the organization.
	//
	// Deprecated: It has no effect on billing and the API ignores it, so the
	// client no longer sends this field. The tax charged on a transaction is
	// that transaction's TaxRate.
	TaxRate *string `json:"-"`

	// Currency is the currency used by the organization.
	Currency *Currency `json:"currency,omitempty"`

	// DefaultLocale is the default locale for the organization.
	DefaultLocale *string `json:"default_locale,omitempty"`

	// BillingMode selects consolidated or independent billing for the new
	// sub-organization. Defaults to consolidated when omitted.
	BillingMode *BillingMode `json:"billing_mode,omitempty"`

	// Users contains optional initial users to create with the organization.
	Users []UserCreateRequest `json:"users,omitempty"`

	// Attributes contains optional organization attributes.
	Attributes []OrganizationAttributeCreate `json:"attributes,omitempty"`
}

// OrganizationUpdateRequest represents a request to update an organization.
type OrganizationUpdateRequest struct {
	// Name is the organization name.
	Name *string `json:"name,omitempty"`

	// Address1 is the first line of the organization's address.
	Address1 *string `json:"address_1,omitempty"`

	// Address2 is the second line of the organization's address.
	Address2 *string `json:"address_2,omitempty"`

	// City is the city of the organization's address.
	City *string `json:"city,omitempty"`

	// State is the state or province of the organization's address.
	State *string `json:"state,omitempty"`

	// PostalCode is the postal code of the organization's address.
	PostalCode *string `json:"postal_code,omitempty"`

	// CountryCode is the ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"country_code,omitempty"`

	// BusinessNumber is the government issued business identifier.
	BusinessNumber *string `json:"business_number,omitempty"`

	// TaxID is the tax ID of the organization.
	TaxID *string `json:"tax_id,omitempty"`

	// TaxIDType is the type of tax ID.
	TaxIDType *string `json:"tax_id_type,omitempty"`

	// TaxRate is the tax rate for the organization, as a decimal string
	// (e.g. "0.19").
	//
	// Deprecated: It has no effect on billing and the API ignores it, so the
	// client no longer sends this field. The tax charged on a transaction is
	// that transaction's TaxRate.
	TaxRate *string `json:"-"`

	// Currency is the currency used by the organization.
	//
	// Deprecated: The API does not accept a currency change on update and
	// silently ignored it, so the client no longer sends this field.
	Currency *Currency `json:"-"`

	// DefaultLocale is the default locale for the organization.
	DefaultLocale *string `json:"default_locale,omitempty"`
}

// OrganizationAttributeCreate represents a request to create an organization attribute.
type OrganizationAttributeCreate struct {
	// Key is the attribute key.
	Key string `json:"key"`

	// Value is the attribute value.
	Value interface{} `json:"value,omitempty"`

	// Private indicates if the attribute is private.
	Private bool `json:"private,omitempty"`

	// Protected indicates if the attribute is protected.
	Protected bool `json:"protected,omitempty"`
}

// OrganizationAttributeUpdateRequest represents a request to update organization attributes.
// The API takes the attributes as a bare JSON array, so the client sends
// Attributes in that form rather than this struct.
type OrganizationAttributeUpdateRequest struct {
	// Attributes contains the attributes to set.
	Attributes []OrganizationAttributeCreate `json:"attributes"`
}

// IPRestriction represents an IP restriction for API access.
type IPRestriction struct {
	// IPRestrictionID is the unique identifier for the restriction.
	IPRestrictionID int `json:"ip_restriction_id"`

	// OrganizationID is the organization this restriction belongs to.
	OrganizationID OrganizationID `json:"organization_id"`

	// IPNetwork is the IP address or CIDR network range.
	IPNetwork string `json:"ip_network"`

	// LastUsedOn is when the restriction was last used.
	LastUsedOn *time.Time `json:"last_used_on,omitempty"`

	// CreatedOn is when the restriction was created.
	CreatedOn time.Time `json:"created_on"`
}

// IPRestrictionListResponse holds the IP restrictions of an organization.
// The API answers with a bare JSON array; the client wraps it in Results.
type IPRestrictionListResponse struct {
	// Results contains the list of IP restrictions.
	Results []IPRestriction `json:"results"`

	// Pagination contains the pagination metadata.
	//
	// Deprecated: The endpoint is not paginated and returns every restriction
	// at once, so Pagination is always zero.
	Pagination Pagination `json:"pagination"`
}

// IPRestrictionCreateRequest represents a request to create an IP restriction.
type IPRestrictionCreateRequest struct {
	// IPNetwork is the IP address or CIDR network range.
	IPNetwork string `json:"ip_network"`
}

// IPRestrictionUpdateRequest represents a request to update an IP restriction.
type IPRestrictionUpdateRequest struct {
	// IPNetwork is the IP address or CIDR network range.
	IPNetwork *string `json:"ip_network,omitempty"`

	// LastUsedOn is the timestamp of the last usage.
	LastUsedOn *time.Time `json:"last_used_on,omitempty"`
}

// Role and RoleListResponse moved to rbac.go and were replaced by RoleDefinition to
// match the new public RBAC role model (label/built_in/"resource:scope" permissions).

// OrganizationAttributesResponse holds organization attributes. The API
// answers with a bare JSON array; the client wraps it in Attributes.
type OrganizationAttributesResponse struct {
	// Attributes contains the list of attributes.
	Attributes []OrganizationAttribute `json:"attributes"`
}

// ProductPricing holds the prices of one product type for an organization
// (GetPricesResponse).
type ProductPricing struct {
	// Prices has one entry per action, product class and period that has a
	// price.
	Prices []PriceInfo `json:"prices"`
}

// PricingOptions narrows a pricing query. All fields are optional.
type PricingOptions struct {
	// ProductAction limits the prices to one action (e.g. create, renew).
	ProductAction BillingTransactionAction

	// ProductClass limits the prices to one product class.
	ProductClass string
}

// PriceInfo represents pricing information.
type PriceInfo struct {
	// ProductType is the product type this price applies to.
	ProductType string `json:"product_type"`

	// Price is the base price.
	Price string `json:"price"`

	// Currency is the currency code.
	Currency Currency `json:"currency"`

	// Period is the pricing period (e.g., 1 year, 2 months).
	Period *PricingPeriod `json:"period,omitempty"`

	// ProductAction is the product action this price applies to.
	ProductAction *string `json:"product_action,omitempty"`

	// ProductClass is the product class this price applies to.
	ProductClass *string `json:"product_class,omitempty"`
}

// PricingPeriod represents a pricing period.
type PricingPeriod struct {
	// Value is the amount of time in the unit.
	Value int `json:"value"`

	// Unit is the unit of the period.
	Unit PeriodUnit `json:"unit"`
}

// BillingTransactionID is a TypeID for billing transactions.
type BillingTransactionID = TypeID

// BillingTransactionProductType represents the product type in a transaction.
type BillingTransactionProductType string

const (
	BillingProductTypeDomain                    BillingTransactionProductType = "domain"
	BillingProductTypeZones                     BillingTransactionProductType = "zones"
	BillingProductTypeEmailForward              BillingTransactionProductType = "email_forward"
	BillingProductTypeDomainForward             BillingTransactionProductType = "domain_forward"
	BillingProductTypeAccountWallet             BillingTransactionProductType = "account_wallet"
	BillingProductTypeVanityNameserver          BillingTransactionProductType = "vanity_nameserver"
	BillingProductTypeWhitelabel                BillingTransactionProductType = "whitelabel_branding"
	BillingProductTypeWhitelabelPlus            BillingTransactionProductType = "whitelabel_branding_plus"
	BillingProductTypeRASDomain                 BillingTransactionProductType = "ras_domain_lifecycle"
	BillingProductTypeAMSDomain                 BillingTransactionProductType = "ams_domain_lifecycle"
	BillingProductTypeAMSMaintenance            BillingTransactionProductType = "ams_maintenance_fee"
	BillingProductTypeDEAuthInfo2               BillingTransactionProductType = "de_authinfo2"
	BillingProductTypeMarketplaceDomainPurchase BillingTransactionProductType = "marketplace_domain_purchase"
)

// BillingTransactionAction represents the action in a transaction.
type BillingTransactionAction string

const (
	BillingActionCreate      BillingTransactionAction = "create"
	BillingActionTransfer    BillingTransactionAction = "transfer"
	BillingActionRenew       BillingTransactionAction = "renew"
	BillingActionRestore     BillingTransactionAction = "restore"
	BillingActionTrade       BillingTransactionAction = "trade"
	BillingActionApplication BillingTransactionAction = "application"
	BillingActionServiceFee  BillingTransactionAction = "service_fee"
	BillingActionUpgradeFee  BillingTransactionAction = "upgrade_fee"
	BillingActionWalletTopUp BillingTransactionAction = "wallet_top_up"
	BillingActionImport      BillingTransactionAction = "import"
)

// BillingTransactionStatus represents the status of a transaction.
type BillingTransactionStatus string

const (
	BillingStatusPending   BillingTransactionStatus = "pending"
	BillingStatusSucceeded BillingTransactionStatus = "succeeded"
	BillingStatusFailed    BillingTransactionStatus = "failed"
	BillingStatusCanceled  BillingTransactionStatus = "canceled"
)

// BillingTransaction represents a billing transaction.
type BillingTransaction struct {
	// BillingTransactionID is the unique identifier for the transaction.
	BillingTransactionID BillingTransactionID `json:"billing_transaction_id"`

	// ProductType is the type of product.
	ProductType BillingTransactionProductType `json:"product_type"`

	// ProductReference is the reference for the product (e.g., domain name).
	ProductReference *string `json:"product_reference,omitempty"`

	// Action is the action performed.
	Action BillingTransactionAction `json:"action"`

	// Status is the transaction status.
	Status BillingTransactionStatus `json:"status"`

	// Volume is the quantity the transaction covers, expressed in Unit.
	Volume string `json:"volume"`

	// Unit is the unit for Volume (e.g. 'y' for years); null when not applicable.
	Unit *string `json:"unit,omitempty"`

	// Price is the base price.
	Price string `json:"price"`

	// TaxRate is the tax rate applied.
	TaxRate string `json:"tax_rate"`

	// TaxAmount is the tax amount.
	TaxAmount string `json:"tax_amount"`

	// Amount is the total amount including tax.
	Amount string `json:"amount"`

	// Currency is the currency code.
	Currency Currency `json:"currency"`

	// OriginalPrice is the original amount in the supplier's base currency (before exchange).
	//
	// Deprecated: BillingTransactionResponse does not carry the exchange
	// details; the API keeps them internally. The client no longer decodes
	// this field, so it is always nil.
	OriginalPrice *string `json:"-"`

	// OriginalCurrency is the currency the original price was in (before exchange).
	//
	// Deprecated: Not part of BillingTransactionResponse; always nil.
	OriginalCurrency *Currency `json:"-"`

	// ExchangeRate is the exchange rate applied to convert from OriginalCurrency to Currency.
	//
	// Deprecated: Not part of BillingTransactionResponse; always nil.
	ExchangeRate *string `json:"-"`

	// CreatedOn is when the transaction was created.
	CreatedOn *time.Time `json:"created_on,omitempty"`

	// UpdatedOn is when the transaction was last updated.
	UpdatedOn *time.Time `json:"updated_on,omitempty"`

	// CompletedOn is when the transaction was completed.
	CompletedOn *time.Time `json:"completed_on,omitempty"`
}

// BillingTransactionListResponse represents the paginated response when listing transactions.
type BillingTransactionListResponse struct {
	// Results contains the list of transactions for the current page.
	Results []BillingTransaction `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// BillingTransactionSortField represents fields for sorting transactions.
type BillingTransactionSortField string

const (
	BillingTransactionSortByProductType BillingTransactionSortField = "product_type"
	BillingTransactionSortByAction      BillingTransactionSortField = "action"
	BillingTransactionSortByStatus      BillingTransactionSortField = "status"
	BillingTransactionSortByCreatedOn   BillingTransactionSortField = "created_on"
	BillingTransactionSortByCompletedOn BillingTransactionSortField = "completed_on"
)

// ListTransactionsOptions contains options for listing transactions.
type ListTransactionsOptions struct {
	// Page is the page number to retrieve (1-indexed).
	Page int

	// PageSize is the number of transactions per page.
	PageSize int

	// SortBy is the field to sort by.
	SortBy BillingTransactionSortField

	// SortOrder is the sort direction.
	SortOrder SortOrder

	// ProductReference filters by product reference (e.g. a domain name).
	ProductReference string

	// ProductType filters by product type.
	ProductType BillingTransactionProductType

	// Action filters by action type.
	Action BillingTransactionAction

	// Status filters by transaction status.
	Status BillingTransactionStatus

	// CreatedAfter filters transactions created after this time.
	CreatedAfter *time.Time

	// CreatedBefore filters transactions created before this time.
	CreatedBefore *time.Time

	// CompletedAfter filters transactions completed after this time.
	CompletedAfter *time.Time

	// CompletedBefore filters transactions completed before this time.
	CompletedBefore *time.Time
}

// InvoiceDocumentType distinguishes an invoice from a payment receipt.
type InvoiceDocumentType string

const (
	// InvoiceDocumentTypeInvoice marks a billing invoice.
	InvoiceDocumentTypeInvoice InvoiceDocumentType = "invoice"

	// InvoiceDocumentTypeReceipt marks a payment receipt.
	InvoiceDocumentTypeReceipt InvoiceDocumentType = "receipt"
)

// InvoiceResponseStatus represents the status of an invoice.
type InvoiceResponseStatus string

const (
	InvoiceStatusDraft     InvoiceResponseStatus = "draft"
	InvoiceStatusFinalized InvoiceResponseStatus = "finalized"
	InvoiceStatusFailed    InvoiceResponseStatus = "failed"
	InvoiceStatusPending   InvoiceResponseStatus = "pending"
	InvoiceStatusVoided    InvoiceResponseStatus = "voided"
)

// InvoiceResponseType represents the type of an invoice.
type InvoiceResponseType string

const (
	InvoiceTypeSubscription       InvoiceResponseType = "subscription"
	InvoiceTypeAddOn              InvoiceResponseType = "add_on"
	InvoiceTypeCredit             InvoiceResponseType = "credit"
	InvoiceTypeOneOff             InvoiceResponseType = "one_off"
	InvoiceTypeAdvanceCharges     InvoiceResponseType = "advance_charges"
	InvoiceTypeProgressiveBilling InvoiceResponseType = "progressive_billing"
)

// InvoiceResponsePaymentStatus represents the payment status of an invoice.
type InvoiceResponsePaymentStatus string

const (
	InvoicePaymentStatusPending   InvoiceResponsePaymentStatus = "pending"
	InvoicePaymentStatusFailed    InvoiceResponsePaymentStatus = "failed"
	InvoicePaymentStatusSucceeded InvoiceResponsePaymentStatus = "succeeded"
)

// Invoice represents a billing invoice.
type Invoice struct {
	// ExternalID is the Lago (external) ID for this invoice.
	ExternalID string `json:"external_id"`

	// DocumentType says whether this is an invoice or a payment receipt.
	DocumentType InvoiceDocumentType `json:"document_type"`

	// Number is the human-readable invoice number.
	Number string `json:"number"`

	// IssuingDate is when the invoice was issued.
	IssuingDate *time.Time `json:"issuing_date,omitempty"`

	// PaymentDueDate is when payment is due.
	PaymentDueDate *time.Time `json:"payment_due_date,omitempty"`

	// InvoiceType is the type of the invoice.
	InvoiceType InvoiceResponseType `json:"invoice_type"`

	// Status is the invoice status.
	Status InvoiceResponseStatus `json:"status"`

	// PaymentStatus is the payment status.
	PaymentStatus InvoiceResponsePaymentStatus `json:"payment_status"`

	// PaymentOverdue indicates whether payment is overdue.
	PaymentOverdue bool `json:"payment_overdue"`

	// Currency is the currency code.
	Currency Currency `json:"currency"`

	// Amount is the total invoice amount.
	Amount string `json:"amount"`

	// FeesAmount is the fees amount.
	FeesAmount string `json:"fees_amount"`

	// TaxesAmount is the taxes amount.
	TaxesAmount string `json:"taxes_amount"`

	// FileURL is the URL to download the invoice PDF.
	FileURL *string `json:"file_url,omitempty"`
}

// ListInvoicesOptions paginates a list of billing documents. Receipts share
// the invoice shape and are listed with the same options.
type ListInvoicesOptions struct {
	// Page is the page number to retrieve (1-indexed).
	Page int

	// PageSize is the number of documents per page.
	PageSize int
}

// InvoiceListResponse represents the paginated response when listing invoices.
type InvoiceListResponse struct {
	// Results contains the list of invoices for the current page.
	Results []Invoice `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// UsageProduct is a metered product with a usage series.
type UsageProduct string

// UsageProductAIInference meters AI inference tokens and requests.
const UsageProductAIInference UsageProduct = "ai_inference"

// UsageGranularity is the bucket size of a usage series.
type UsageGranularity string

const (
	// UsageGranularityDay buckets usage per day.
	UsageGranularityDay UsageGranularity = "day"

	// UsageGranularityWeek buckets usage per week.
	UsageGranularityWeek UsageGranularity = "week"

	// UsageGranularityMonth buckets usage per month.
	UsageGranularityMonth UsageGranularity = "month"
)

// UsageOptions narrows a usage query to a date range. Dates are sent as
// YYYY-MM-DD. Granularity applies to the series only, not to the summary.
// StartDate and EndDate are required by the API.
type UsageOptions struct {
	// StartDate is the first day to report on. Required.
	StartDate *time.Time

	// EndDate is the last day to report on. Required.
	EndDate *time.Time

	// Granularity is the bucket size of the series.
	Granularity UsageGranularity
}

// AIInferenceUsageSeries is AI inference usage bucketed over time.
type AIInferenceUsageSeries struct {
	// Product is the metered product.
	Product UsageProduct `json:"product"`

	// Granularity is the bucket size.
	Granularity UsageGranularity `json:"granularity"`

	// StartDate is the first day covered, as YYYY-MM-DD.
	StartDate string `json:"start_date"`

	// EndDate is the last day covered, as YYYY-MM-DD.
	EndDate string `json:"end_date"`

	// Buckets are the per-period usage buckets.
	Buckets []AIInferenceUsageBucket `json:"buckets"`
}

// AIInferenceUsageSummary is AI inference usage totalled over a date range.
type AIInferenceUsageSummary struct {
	// Product is the metered product.
	Product UsageProduct `json:"product"`

	// StartDate is the first day covered, as YYYY-MM-DD.
	StartDate string `json:"start_date"`

	// EndDate is the last day covered, as YYYY-MM-DD.
	EndDate string `json:"end_date"`

	// Groups are the per-model totals.
	Groups []AIInferenceUsageGroup `json:"groups"`
}

// AIInferenceUsageBucket is the usage of one period.
type AIInferenceUsageBucket struct {
	// PeriodStart is the first day of the bucket, as YYYY-MM-DD.
	PeriodStart string `json:"period_start"`

	// Groups are the per-model totals within the bucket.
	Groups []AIInferenceUsageGroup `json:"groups"`
}

// AIInferenceUsageGroup is the usage of one model.
type AIInferenceUsageGroup struct {
	// Model is the model the usage is attributed to.
	Model string `json:"model"`

	// InputTokens is the number of input tokens.
	InputTokens int64 `json:"input_tokens"`

	// OutputTokens is the number of output tokens.
	OutputTokens int64 `json:"output_tokens"`

	// CacheReadTokens is the number of tokens read from the prompt cache.
	CacheReadTokens int64 `json:"cache_read_tokens"`

	// CacheWriteTokens is the number of tokens written to the prompt cache.
	CacheWriteTokens int64 `json:"cache_write_tokens"`

	// RequestCount is the number of requests.
	RequestCount int64 `json:"request_count"`
}
