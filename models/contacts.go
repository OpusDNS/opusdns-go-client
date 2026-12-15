// Package models contains all the data types for the OpusDNS API.
package models

import "time"

// ContactID is a TypeID for contacts.
type ContactID = TypeID

// ContactSortField represents fields that can be used for sorting contacts.
type ContactSortField string

const (
	ContactSortByFirstName ContactSortField = "first_name"
	ContactSortByLastName  ContactSortField = "last_name"
	ContactSortByEmail     ContactSortField = "email"
	ContactSortByCreatedOn ContactSortField = "created_on"
)

// RegistryHandleAttributeType represents TLD-specific contact attribute types.
type RegistryHandleAttributeType string

const (
	RegistryAttrATExtContactType            RegistryHandleAttributeType = "at-ext-contact:type"
	RegistryAttrDEContactType               RegistryHandleAttributeType = "DE_CONTACT_TYPE"
	RegistryAttrDNSBEType                   RegistryHandleAttributeType = "dnsbe:type"
	RegistryAttrEURIDType                   RegistryHandleAttributeType = "eurid:type"
	RegistryAttrAFNICContactType            RegistryHandleAttributeType = "AFNIC_CONTACT_TYPE"
	RegistryAttrAFNICPPFirstName            RegistryHandleAttributeType = "AFNIC_PP_FIRST_NAME"
	RegistryAttrAFNICPMLegalStatus          RegistryHandleAttributeType = "AFNIC_PM_LEGAL_STATUS"
	RegistryAttrAFNICPMSIREN                RegistryHandleAttributeType = "AFNIC_PM_SIREN"
	RegistryAttrAFNICPMVAT                  RegistryHandleAttributeType = "AFNIC_PM_VAT"
	RegistryAttrAFNICPMTrademark            RegistryHandleAttributeType = "AFNIC_PM_TRADEMARK"
	RegistryAttrAFNICPMAssocWaldec          RegistryHandleAttributeType = "AFNIC_PM_ASSOC_WALDEC"
	RegistryAttrAFNICPMAssocPublDate        RegistryHandleAttributeType = "AFNIC_PM_ASSOC_PUBL_DATE"
	RegistryAttrAFNICPMAssocPublAnnounce    RegistryHandleAttributeType = "AFNIC_PM_ASSOC_PUBL_ANNOUNCE"
	RegistryAttrAFNICPMAssocPublPage        RegistryHandleAttributeType = "AFNIC_PM_ASSOC_PUBL_PAGE"
	RegistryAttrAFNICPMAssocDecl            RegistryHandleAttributeType = "AFNIC_PM_ASSOC_DECL"
	RegistryAttrAFNICPMDUNS                 RegistryHandleAttributeType = "AFNIC_PM_DUNS"
	RegistryAttrAFNICPMLocal                RegistryHandleAttributeType = "AFNIC_PM_LOCAL"
	RegistryAttrAFNICIDStatus               RegistryHandleAttributeType = "AFNIC_ID_STATUS"
	RegistryAttrAFNICReachableMedia         RegistryHandleAttributeType = "AFNIC_REACHABLE_MEDIA"
	RegistryAttrAFNICReachableStatus        RegistryHandleAttributeType = "AFNIC_REACHABLE_STATUS"
	RegistryAttrAFNICRestrictedPublication  RegistryHandleAttributeType = "AFNIC_RESTRICTED_PUBLICATION"
	RegistryAttrROTLDContactType            RegistryHandleAttributeType = "ROTLD_CONTACT_TYPE"
	RegistryAttrROTLDCNPFiscalCode          RegistryHandleAttributeType = "ROTLD_CNP_FISCAL_CODE"
	RegistryAttrROTLDIDNumber               RegistryHandleAttributeType = "ROTLD_ID_NUMBER"
	RegistryAttrROTLDRegistrationNumber     RegistryHandleAttributeType = "ROTLD_REGISTRATION_NUMBER"
	RegistryAttrROTLDDomainName             RegistryHandleAttributeType = "ROTLD_DOMAIN_NAME"
	RegistryAttrNOMINETContactType          RegistryHandleAttributeType = "NOMINET_CONTACT_TYPE"
	RegistryAttrNOMINETCoNo                 RegistryHandleAttributeType = "NOMINET_CO_NO"
	RegistryAttrNOMINETTradName             RegistryHandleAttributeType = "NOMINET_TRAD_NAME"
	RegistryAttrCIRACPR                     RegistryHandleAttributeType = "CIRA_CPR"
	RegistryAttrSIDNLegalForm               RegistryHandleAttributeType = "SIDN_LEGAL_FORM"
	RegistryAttrSIDNLegalRegNo              RegistryHandleAttributeType = "SIDN_LEGAL_REG_NO"
	RegistryAttrUSNexusCategory             RegistryHandleAttributeType = "US_NEXUS_CATEGORY"
	RegistryAttrUSNexusCountryCode          RegistryHandleAttributeType = "US_NEXUS_COUNTRY_CODE"
	RegistryAttrUSAppPurpose                RegistryHandleAttributeType = "US_APP_PURPOSE"
	RegistryAttrNICITEntityType             RegistryHandleAttributeType = "NIC_IT_ENTITY_TYPE"
	RegistryAttrNICITRegCode                RegistryHandleAttributeType = "NIC_IT_REG_CODE"
	RegistryAttrCZNICIdentType              RegistryHandleAttributeType = "CZ_NIC_IDENT_TYPE"
	RegistryAttrCZNICIdentValue             RegistryHandleAttributeType = "CZ_NIC_IDENT_VALUE"
	RegistryAttrCZNICVAT                    RegistryHandleAttributeType = "CZ_NIC_VAT"
	RegistryAttrCZNICNotifyEmail            RegistryHandleAttributeType = "CZ_NIC_NOTIFY_EMAIL"
	RegistryAttrDNSLUContactRole            RegistryHandleAttributeType = "DNS_LU_CONTACT_ROLE"
	RegistryAttrSKNICLegalForm              RegistryHandleAttributeType = "SK_NIC_LEGAL_FORM"
	RegistryAttrSKNICIdentValue             RegistryHandleAttributeType = "SK_NIC_IDENT_VALUE"
	RegistryAttrDEAbuseURITemplate          RegistryHandleAttributeType = "DE_ABUSE_URI_TEMPLATE"
	RegistryAttrDEGeneralRequestURITemplate RegistryHandleAttributeType = "DE_GENERAL_REQUEST_URI_TEMPLATE"
	RegistryAttrDNSPTMobile                 RegistryHandleAttributeType = "DNS_PT_MOBILE"
	RegistryAttrDNSPTNIS2ValidatedOn        RegistryHandleAttributeType = "DNS_PT_NIS2_VALIDATED_ON"
	RegistryAttrDNSPTVAT                    RegistryHandleAttributeType = "DNS_PT_VAT"
	RegistryAttrDOMREGLTContactRole         RegistryHandleAttributeType = "DOMREG_LT_CONTACT_ROLE"
	RegistryAttrDOMREGLTOrgCode             RegistryHandleAttributeType = "DOMREG_LT_ORG_CODE"
	RegistryAttrEURIDCountryOfCitizenship   RegistryHandleAttributeType = "EURID_COUNTRY_OF_CITIZENSHIP"
	RegistryAttrInternetEEIdentCC           RegistryHandleAttributeType = "INTERNET_EE_IDENT_CC"
	RegistryAttrInternetEEIdentType         RegistryHandleAttributeType = "INTERNET_EE_IDENT_TYPE"
	RegistryAttrInternetEEIdentValue        RegistryHandleAttributeType = "INTERNET_EE_IDENT_VALUE"
	RegistryAttrNICLVRegNr                  RegistryHandleAttributeType = "NIC_LV_REG_NR"
	RegistryAttrNICLVVATNr                  RegistryHandleAttributeType = "NIC_LV_VAT_NR"
	RegistryAttrNORIDContactType            RegistryHandleAttributeType = "NOR_ID_CONTACT_TYPE"
	RegistryAttrNORIDIdentityType           RegistryHandleAttributeType = "NOR_ID_IDENTITY_TYPE"
	RegistryAttrNORIDIdentityValue          RegistryHandleAttributeType = "NOR_ID_IDENTITY_VALUE"
	RegistryAttrPunktumDKContactVerified    RegistryHandleAttributeType = "PUNKTUM_DK_CONTACT_VERIFIED"
	RegistryAttrPunktumDKCVR                RegistryHandleAttributeType = "PUNKTUM_DK_CVR"
	RegistryAttrPunktumDKEAN                RegistryHandleAttributeType = "PUNKTUM_DK_EAN"
	RegistryAttrPunktumDKMobilephone        RegistryHandleAttributeType = "PUNKTUM_DK_MOBILEPHONE"
	RegistryAttrPunktumDKPNumber            RegistryHandleAttributeType = "PUNKTUM_DK_PNUMBER"
	RegistryAttrPunktumDKSecondaryEmail     RegistryHandleAttributeType = "PUNKTUM_DK_SECONDARY_EMAIL"
	RegistryAttrPunktumDKSoleProprietorship RegistryHandleAttributeType = "PUNKTUM_DK_SOLE_PROPRIETORSHIP"
	RegistryAttrPunktumDKUserType           RegistryHandleAttributeType = "PUNKTUM_DK_USER_TYPE"
	RegistryAttrRegisterSIContactType       RegistryHandleAttributeType = "REGISTER_SI_CONTACT_TYPE"
	RegistryAttrRegistrySEOrgNo             RegistryHandleAttributeType = "REGISTRY_SE_ORG_NO"
	RegistryAttrRegistrySEVATNo             RegistryHandleAttributeType = "REGISTRY_SE_VAT_NO"
	RegistryAttrSIDNRegistrantType          RegistryHandleAttributeType = "SIDN_REGISTRANT_TYPE"
	RegistryAttrSIDNRegistrationNumber      RegistryHandleAttributeType = "SIDN_REGISTRATION_NUMBER"
	RegistryAttrSponsoringClientID          RegistryHandleAttributeType = "SPONSORING_CLIENT_ID"
)

// Contact represents a contact in the system.
type Contact struct {
	// ContactID is the unique identifier for the contact.
	ContactID ContactID `json:"contact_id"`

	// OrganizationID is the organization that owns this contact.
	OrganizationID TypeID `json:"organization_id,omitempty"`

	// FirstName is the contact's first name.
	FirstName string `json:"first_name"`

	// LastName is the contact's last name.
	LastName string `json:"last_name"`

	// Org is the contact's organization (optional).
	Org *string `json:"org,omitempty"`

	// Title is the contact's title (optional, e.g., "Mr.", "Dr.").
	Title *string `json:"title,omitempty"`

	// Email is the contact's email address.
	Email string `json:"email"`

	// Phone is the contact's phone number in E.164 format.
	Phone string `json:"phone"`

	// Fax is the contact's fax number (optional).
	Fax *string `json:"fax,omitempty"`

	// Street is the street address.
	Street string `json:"street"`

	// City is the city.
	City string `json:"city"`

	// State is the state or province (optional).
	State *string `json:"state,omitempty"`

	// PostalCode is the postal or ZIP code.
	PostalCode string `json:"postal_code"`

	// Country is the two-letter country code (ISO 3166-1 alpha-2).
	Country string `json:"country"`

	// Disclose indicates whether contact information should be publicly disclosed.
	Disclose bool `json:"disclose"`

	// CreatedOn is when the contact was created.
	CreatedOn *time.Time `json:"created_on,omitempty"`

	// AttributeSets are the registry attribute sets linked to this contact.
	AttributeSets []ContactAttributeLinkDetail `json:"attribute_sets,omitempty"`

	// Tags are the tags assigned to this contact. Only present when tags are
	// requested via Include.
	Tags []TagEnriched `json:"tags,omitempty"`

	// StatusTags are the status tags assigned to this contact. Only present
	// when tags are requested via Include.
	StatusTags []StatusTagResponse `json:"status_tags,omitempty"`

	// Completeness says whether the contact passed the contact create
	// validation when it was stored.
	Completeness ContactCompleteness `json:"completeness,omitempty"`

	// IncompleteFields are the fields that fail the contact create validation
	// today; empty when none do. It can disagree with Completeness when the
	// rules changed since the contact was stored.
	IncompleteFields []string `json:"incomplete_fields,omitempty"`
}

// ContactCompleteness says whether a stored contact passes the contact create
// validation.
type ContactCompleteness string

const (
	ContactComplete   ContactCompleteness = "complete"
	ContactIncomplete ContactCompleteness = "incomplete"
)

// FullName returns the contact's full name.
func (c *Contact) FullName() string {
	if c.Title != nil && *c.Title != "" {
		return *c.Title + " " + c.FirstName + " " + c.LastName
	}
	return c.FirstName + " " + c.LastName
}

// ContactListResponse represents the paginated response when listing contacts.
type ContactListResponse struct {
	// Results contains the list of contacts for the current page.
	Results []Contact `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// ContactCreateRequest represents a request to create a new contact.
type ContactCreateRequest struct {
	// FirstName is the contact's first name.
	FirstName string `json:"first_name"`

	// LastName is the contact's last name.
	LastName string `json:"last_name"`

	// Org is the contact's organization (optional).
	Org *string `json:"org,omitempty"`

	// Title is the contact's title (optional).
	Title *string `json:"title,omitempty"`

	// Email is the contact's email address.
	Email string `json:"email"`

	// Phone is the contact's phone number in E.164 format (e.g., "+1.2125551234").
	Phone string `json:"phone"`

	// Fax is the contact's fax number (optional).
	Fax *string `json:"fax,omitempty"`

	// Street is the street address.
	Street string `json:"street"`

	// City is the city.
	City string `json:"city"`

	// State is the state or province (optional).
	State *string `json:"state,omitempty"`

	// PostalCode is the postal or ZIP code.
	PostalCode string `json:"postal_code"`

	// Country is the two-letter country code (ISO 3166-1 alpha-2).
	Country string `json:"country"`

	// Disclose indicates whether contact information should be publicly disclosed.
	Disclose bool `json:"disclose"`
}

// VerificationType is how the verification token is retrieved.
type VerificationType string

const (
	// VerificationTypeAPI retrieves the token via the API.
	VerificationTypeAPI VerificationType = "api"

	// VerificationTypeEmail retrieves the token via email.
	VerificationTypeEmail VerificationType = "email"
)

// EmailVerificationStatus is the current status of a contact email verification.
type EmailVerificationStatus string

const (
	EmailVerificationVerified EmailVerificationStatus = "verified"
	EmailVerificationPending  EmailVerificationStatus = "pending"
	EmailVerificationCanceled EmailVerificationStatus = "canceled"
)

// ContactVerification represents a contact verification response. It models
// three schemas: ContactVerificationEmailResponse and
// ContactVerificationApiResponse, which RequestVerification receives, and
// ContactVerificationResponse, which GetVerificationStatus receives. Only
// ContactVerificationApiResponse carries a token.
type ContactVerification struct {
	// ContactVerificationID is the unique identifier for the verification.
	ContactVerificationID TypeID `json:"contact_verification_id,omitempty"`

	// ContactID is the ID of the contact being verified.
	ContactID ContactID `json:"contact_id,omitempty"`

	// Type is the type of verification.
	Type VerificationType `json:"type"`

	// Status is the verification status.
	Status EmailVerificationStatus `json:"status,omitempty"`

	// Token is the token to verify the email address. Only RequestVerification
	// with VerificationTypeAPI returns it; it is nil everywhere else.
	Token *string `json:"token,omitempty"`

	// VerifiedOn is when the verification was verified.
	VerifiedOn *time.Time `json:"verified_on,omitempty"`

	// CanceledOn is when the verification was cancelled.
	CanceledOn *time.Time `json:"canceled_on,omitempty"`

	// CreatedOn is when the verification was requested.
	CreatedOn *time.Time `json:"created_on,omitempty"`

	// UpdatedOn is when the verification was last updated.
	UpdatedOn *time.Time `json:"updated_on,omitempty"`
}

// ContactVerificationRequest represents a request to verify a contact.
type ContactVerificationRequest struct {
	// Token is the verification token (when verifying).
	Token string `json:"token,omitempty"`
}

// ContactVerificationCase is a verification case about a contact, with the
// domain it is on.
type ContactVerificationCase struct {
	DomainVerification

	// DomainID is the domain the case is on.
	DomainID DomainID `json:"domain_id"`

	// DomainName is the name of that domain.
	DomainName string `json:"domain_name"`
}

// ContactVerificationCaseListResponse is a page of a contact's verification
// cases.
type ContactVerificationCaseListResponse struct {
	// Results contains the verification cases of the current page.
	Results []ContactVerificationCase `json:"results"`

	// Pagination contains the pagination metadata.
	Pagination Pagination `json:"pagination"`
}

// ListContactVerificationCasesOptions contains options for listing the
// verification cases of a contact.
type ListContactVerificationCasesOptions struct {
	// Page is the page number to retrieve (1-indexed).
	Page int

	// PageSize is the number of cases per page.
	PageSize int
}

// ListContactsOptions contains options for listing contacts.
type ListContactsOptions struct {
	// Page is the page number to retrieve (1-indexed).
	Page int

	// PageSize is the number of contacts per page.
	PageSize int

	// SortBy is the field to sort by.
	SortBy ContactSortField

	// SortOrder is the sort direction.
	SortOrder SortOrder

	// TagIDs filters by tag IDs. Multiple values are sent as repeated tag_ids params.
	TagIDs []TagID

	// TagMode controls whether any or all tag IDs must match.
	TagMode TagFilterMode

	// Search is an optional search query to filter contacts.
	Search string

	// FirstName filters by first name.
	FirstName string

	// LastName filters by last name.
	LastName string

	// Email filters by email address.
	Email string

	// Country filters by country code.
	Country string

	// CreatedAfter filters contacts created after this time.
	CreatedAfter *time.Time

	// CreatedBefore filters contacts created before this time.
	CreatedBefore *time.Time

	// Include requests additional response data.
	Include []ContactIncludeField

	// InUse filters by whether the contact is referenced by a domain in any
	// role (registrant, admin, tech or billing).
	InUse *bool

	// StatusTags filters by status tag. Multiple values are sent as repeated
	// status_tags params.
	StatusTags []StatusTagType

	// StatusTagMode controls whether any, all or none of StatusTags must match.
	StatusTagMode TagFilterMode

	// HasTags filters by whether the contact has any tags.
	HasTags *bool
}

// ContactIncludeField represents optional contact response expansions.
type ContactIncludeField string

const (
	// ContactIncludeTags includes tags assigned to the contact when supported by the API.
	ContactIncludeTags ContactIncludeField = "tags"
)

// GetContactOptions asks for additional data when retrieving one contact.
type GetContactOptions struct {
	// Include requests additional response data, such as the contact's tags.
	Include []ContactIncludeField
}

// ContactAttributeDefinition defines a TLD-specific contact attribute.
type ContactAttributeDefinition struct {
	// Key is the unique identifier for the attribute.
	Key RegistryHandleAttributeType `json:"key"`

	// Type is the data type of the attribute (enum, string, boolean,
	// datetime, integer, country_code or uri_template).
	Type string `json:"type"`

	// Values contains allowed values for enum types.
	Values []string `json:"values,omitempty"`

	// Required indicates if this attribute is required.
	Required bool `json:"required,omitempty"`

	// ContactRoles lists the contact roles the attribute applies to. Empty
	// means every role.
	ContactRoles []DomainContactType `json:"contact_roles,omitempty"`

	// Conditions must all hold for the attribute to apply.
	Conditions []AttributeCondition `json:"conditions,omitempty"`

	// Description provides a human-readable description.
	//
	// Deprecated: The API does not send a description, so the client no
	// longer decodes one and it is always empty.
	Description string `json:"-"`
}

// ConditionOperator compares an attribute with the value of an
// AttributeCondition.
type ConditionOperator string

const (
	ConditionOperatorEquals    ConditionOperator = "equals"
	ConditionOperatorNotEquals ConditionOperator = "not_equals"
	ConditionOperatorIn        ConditionOperator = "in"
	ConditionOperatorNotIn     ConditionOperator = "not_in"
)

// AttributeCondition makes an attribute apply only when another attribute
// has, or does not have, a given value.
type AttributeCondition struct {
	// Field is the attribute the condition looks at.
	Field RegistryHandleAttributeType `json:"field"`

	// Operator is how Field is compared with Value.
	Operator ConditionOperator `json:"operator"`

	// Value is a string for equals/not_equals and a []interface{} of strings
	// for in/not_in.
	Value interface{} `json:"value"`
}

// ContactRoleAttributeRequirement defines attribute requirements for a contact role.
type ContactRoleAttributeRequirement struct {
	// Role is the contact role this requirement applies to.
	Role DomainContactType `json:"role"`

	// Attributes is the list of required attribute keys.
	Attributes []RegistryHandleAttributeType `json:"attributes"`
}
