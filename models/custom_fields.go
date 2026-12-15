// Package models contains all the data types for the OpusDNS API.
package models

import "time"

// CustomFieldID is a TypeID for custom fields (prefix "custom_field_").
type CustomFieldID = TypeID

// CustomFieldType is the type of value a custom field holds.
type CustomFieldType string

const (
	// CustomFieldTypeString holds a string; its config's max_length is at
	// most 255.
	CustomFieldTypeString CustomFieldType = "string"

	// CustomFieldTypeText holds a longer string; its config's max_length is
	// at most 4000.
	CustomFieldTypeText CustomFieldType = "text"

	// CustomFieldTypeNumber holds a number; its config may set min and max.
	CustomFieldTypeNumber CustomFieldType = "number"

	// CustomFieldTypeBoolean holds true or false.
	CustomFieldTypeBoolean CustomFieldType = "boolean"

	// CustomFieldTypeSelect holds one of the options in its config.
	CustomFieldTypeSelect CustomFieldType = "select"

	// CustomFieldTypePrice holds an amount and a currency, such as
	// {"amount": "12.50", "currency": "EUR"}; its config lists the currencies.
	CustomFieldTypePrice CustomFieldType = "price"
)

// CustomField is the definition of a custom field, as an organization's
// custom fields list returns it (CustomFieldResponse).
type CustomField struct {
	// CustomFieldID is the unique identifier of the field.
	CustomFieldID CustomFieldID `json:"custom_field_id"`

	// OrganizationID is the organization that defines the field.
	OrganizationID OrganizationID `json:"organization_id"`

	// Key identifies the field, unique across the organization's lineage and
	// its sub-organizations for its object type.
	Key string `json:"key"`

	// Label is a human-readable label for the field.
	Label string `json:"label"`

	// Type is the type of value the field holds; it cannot be changed once
	// the field is created.
	Type CustomFieldType `json:"type"`

	// Config is the type-specific configuration, such as options or a default.
	Config map[string]interface{} `json:"config,omitempty"`

	// Priority is the sort position of the field; it is not unique.
	Priority int `json:"priority"`

	// Required indicates every object must carry a value for the field.
	Required bool `json:"required"`

	// Visible indicates the field is shown by default.
	Visible bool `json:"visible"`

	// Inherited indicates an ancestor organization defines the field, so it
	// is read-only here.
	Inherited bool `json:"inherited"`

	// CreatedOn is when the field was created.
	CreatedOn *time.Time `json:"created_on,omitempty"`

	// UpdatedOn is when the field was last updated.
	UpdatedOn *time.Time `json:"updated_on,omitempty"`
}

// ObjectCustomField is a custom field as it applies to one object: the
// definition the object's owner sees, with the object's value
// (ObjectCustomFieldResponse).
type ObjectCustomField struct {
	// CustomFieldID is the unique identifier of the field; address the field
	// by it rather than by key.
	CustomFieldID CustomFieldID `json:"custom_field_id"`

	// Key identifies the field, unique across the organization's lineage and
	// its sub-organizations for its object type.
	Key string `json:"key"`

	// Label is a human-readable label for the field.
	Label string `json:"label"`

	// Type is the type of value the field holds.
	Type CustomFieldType `json:"type"`

	// Config is the type-specific configuration, such as options or a default.
	Config map[string]interface{} `json:"config,omitempty"`

	// Priority is the sort position of the field; it is not unique.
	Priority int `json:"priority"`

	// Required indicates every object must carry a value for the field.
	Required bool `json:"required"`

	// Visible indicates the field is shown by default.
	Visible bool `json:"visible"`

	// Inherited indicates an ancestor of the object's owner defines the field.
	Inherited bool `json:"inherited"`

	// Value is the object's value for the field, any JSON type; nil when the
	// object has none.
	Value interface{} `json:"value"`
}

// CustomFieldValue sets one custom field of an object: in DomainCreateRequest
// and DomainTransferRequest (CustomFieldInitialValue), and in
// CustomFieldChanges.Add (CustomFieldValueSet). Name the field by
// CustomFieldID, which is preferred, or by Key.
type CustomFieldValue struct {
	// CustomFieldID is the field's identifier; preferred over Key.
	CustomFieldID CustomFieldID `json:"custom_field_id,omitempty"`

	// Key is the field's key, resolved to the organization's own field
	// first, then to the nearest ancestor's.
	Key string `json:"key,omitempty"`

	// Value is the value to set, any JSON type, validated for the field's
	// type. It is always sent: nil sends null, which leaves the field empty
	// on a create or transfer instead of giving it its default, and removes
	// the value in CustomFieldChanges.Add.
	Value interface{} `json:"value"`
}

// CustomFieldRef names one custom field, by CustomFieldID or by Key.
type CustomFieldRef struct {
	// CustomFieldID is the field's identifier; preferred over Key.
	CustomFieldID CustomFieldID `json:"custom_field_id,omitempty"`

	// Key is the field's key, resolved to the organization's own field
	// first, then to the nearest ancestor's.
	Key string `json:"key,omitempty"`
}

// CustomFieldChanges sets and removes custom field values of one object in
// DomainUpdateRequest. A field left out keeps its value.
type CustomFieldChanges struct {
	// Add are values to set, replacing a value the field already has.
	Add []CustomFieldValue `json:"add,omitempty"`

	// Remove are fields whose value to remove; a required field cannot be
	// removed.
	Remove []CustomFieldRef `json:"remove,omitempty"`
}
