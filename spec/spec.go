package spec

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

//
// Public values
//

// A set of constants for the different types of possible OpenAPI parameters.
const (
	ParameterPath  = "path"
	ParameterQuery = "query"
)

// A set of constant for the named types available in JSON Schema.
const (
	TypeArray   = "array"
	TypeBoolean = "boolean"
	TypeInteger = "integer"
	TypeNumber  = "number"
	TypeObject  = "object"
	TypeString  = "string"
)

//
// Public types
//

// Components is a struct for the components section of an OpenAPI
// specification.
type Components struct {
	Schemas map[string]*Schema `json:"schemas"`
}

// ExpansionResources is a struct for possible expansions in a resource.
type ExpansionResources struct {
	OneOf []*Schema `json:"oneOf"`
}

// Fixtures is a struct for a set of companion fixtures for an OpenAPI
// specification.
type Fixtures struct {
	Resources map[ResourceID]interface{} `json:"resources"`
}

// HTTPVerb is a type for an HTTP verb like GET, POST, etc.
type HTTPVerb string

// Info is the `info` portion of an OpenAPI specification that contains meta
// information about it.
type Info struct {
	// Version is the Stripe API version represented in the specification. It
	// takes a date-based form like `2019-02-19`.
	Version string `json:"version"`
}

// This is a list of fields that either we handle properly or we're confident
// it's safe to ignore. Fields not in this list are handled as follows:
//
//   - Vendor extensions (prefixed with `x-`) are silently ignored.
//   - Fields in unsupportedSchemaFields cause an error, since ignoring them
//     would change the meaning of the schema.
//   - Anything else is ignored, but recorded so it can be surfaced as a warning
//     at startup (see Spec.UnrecognizedSchemaFields).
var supportedSchemaFields = []string{
	"$ref",
	"additionalProperties",
	"anyOf",
	"description",
	"enum",
	"format",
	"items",
	"maxLength",
	"nullable",
	"pattern",
	"properties",
	"required",
	"title",
	"type",
	"x-expandableFields",
	"x-expansionResources",
	"x-resourceId",

	// This is currently being used to store additional metadata for our SDKs. It's
	// passed through our Spec and should be ignored
	"x-stripeResource",
	"x-stripeOperations",
	"x-stripeParam",
	"x-stripeEvent",
	"x-stripeEnum",
	"x-stripeMostCommon",
	// This isn't used in our SDK, but is additional metadata unnecessary for
	// stripe-mock.
	"deprecated",

	// This is currently a hint for the server-side so I haven't included it in
	// Schema yet. If we do start validating responses that come out of
	// stripe-mock, we may need to observe this as well.
	"x-stripeBypassValidation",

	// A stable identifier for schema elements, used for tracking across spec
	// versions. Not needed by stripe-mock.
	"x-stableId",

	// Bounds on array length and map size. stripe-mock doesn't enforce these,
	// so they're safe to ignore.
	"maxItems",
	"maxProperties",
	"minItems",
	"minProperties",

	// Bounds on string length and numeric values. stripe-mock doesn't enforce
	// these, so they're safe to ignore.
	"maximum",
	"minLength",
	"minimum",
}

// These are fields that change what values a schema accepts or produces. If we
// were to silently ignore them, stripe-mock would generate or accept the wrong
// data, so encountering one is an error until stripe-mock supports it.
var unsupportedSchemaFields = []string{
	// Alternate reference forms. We only resolve `$ref`, so a schema using one
	// of these would load with no type and no reference.
	"$dynamicRef",
	"$recursiveRef",

	"allOf",
	"const",
	"contains",
	"dependencies",
	"dependentRequired",
	"dependentSchemas",
	"discriminator",
	"else",
	"if",
	"not",
	"oneOf",
	"patternProperties",
	"prefixItems",
	"propertyNames",
	"then",
	"unevaluatedItems",
	"unevaluatedProperties",
}

// Schema is a struct representing a JSON schema.
type Schema struct {
	// AdditionalProperties is either a nil to indicate that no additional
	// properties in the object are allowed (beyond what's in Properties), or a
	// JSON schema that describes the expected format of any additional properties.
	AdditionalProperties        *Schema `json:"-"`
	AdditionalPropertiesAllowed bool
	AnyOf                       []*Schema          `json:"anyOf,omitempty"`
	Enum                        []interface{}      `json:"enum,omitempty"`
	Format                      string             `json:"format,omitempty"`
	Items                       *Schema            `json:"items,omitempty"`
	MaxLength                   int                `json:"maxLength,omitempty"`
	Nullable                    bool               `json:"nullable,omitempty"`
	Pattern                     string             `json:"pattern,omitempty"`
	Properties                  map[string]*Schema `json:"properties,omitempty"`
	Required                    []string           `json:"required,omitempty"`
	Type                        string             `json:"type,omitempty"`

	// Ref is populated if this JSON Schema is actually a JSON reference, and
	// it defines the location of the actual schema definition.
	Ref string `json:"$ref,omitempty"`

	XExpandableFields   *[]string           `json:"x-expandableFields,omitempty"`
	XExpansionResources *ExpansionResources `json:"x-expansionResources,omitempty"`
	XResourceID         string              `json:"x-resourceId,omitempty"`

	// unrecognizedFields are fields found while unmarshaling that stripe-mock
	// doesn't know about and has ignored.
	unrecognizedFields []string
}

func (s *Schema) String() string {
	js, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(js)
}

// UnmarshalJSON is a custom JSON unmarshaling implementation for Schema that
// provides better error messages instead of silently ignoring fields.
func (s *Schema) UnmarshalJSON(data []byte) error {
	var rawFields map[string]interface{}
	err := json.Unmarshal(data, &rawFields)
	if err != nil {
		return err
	}

	additionalPropertiesValue := rawFields["additionalProperties"]

	for _, supportedField := range supportedSchemaFields {
		delete(rawFields, supportedField)
	}
	for _, unsupportedField := range unsupportedSchemaFields {
		if _, ok := rawFields[unsupportedField]; ok {
			return fmt.Errorf(
				"unsupported field in JSON schema: '%s'", unsupportedField)
		}
	}
	var unrecognizedFields []string
	for field := range rawFields {
		if !strings.HasPrefix(field, "x-") {
			unrecognizedFields = append(unrecognizedFields, field)
		}
	}

	// Define a second type that's identical to Schema, but distinct, so that when
	// we call json.Unmarshal it will call the default implementation of
	// unmarshalling a Schema object instead of recursively calling this
	// UnmarshalJSON function again.
	type schemaAlias Schema
	var inner schemaAlias
	err = json.Unmarshal(data, &inner)
	if err != nil {
		return err
	}
	*s = Schema(inner)
	s.unrecognizedFields = unrecognizedFields

	additionalPropertiesBool, ok := additionalPropertiesValue.(bool)

	// AdditionalProperties can be a `false` or `Schema` object for convenience turn
	// load bool and schema into different fields
	if ok {
		s.AdditionalPropertiesAllowed = additionalPropertiesBool
		return nil
	} else {
		s.AdditionalPropertiesAllowed = true
	}

	if additionalPropertiesValue != nil {
		type additionalProperties struct {
			AdditionalProperties *Schema `json:"additionalProperties,omitempty"`
		}
		var addProps additionalProperties
		err = json.Unmarshal(data, &addProps)
		if err != nil {
			return err
		}

		s.AdditionalProperties = addProps.AdditionalProperties
	}

	return nil
}

// MediaType is a struct bucketing a request or response by media type in an
// OpenAPI specification.
type MediaType struct {
	Schema *Schema `json:"schema"`
}

// Operation is a struct representing a possible HTTP operation in an OpenAPI
// specification.
type Operation struct {
	Description string                  `json:"description"`
	OperationID string                  `json:"operation_id"`
	Parameters  []*Parameter            `json:"parameters"`
	RequestBody *RequestBody            `json:"requestBody"`
	Responses   map[StatusCode]Response `json:"responses"`
}

// Parameter is a struct representing a request parameter to an HTTP operation
// in an OpenAPI specification.
type Parameter struct {
	Description string  `json:"description"`
	In          string  `json:"in"`
	Name        string  `json:"name"`
	Required    bool    `json:"required"`
	Schema      *Schema `json:"schema"`
}

// Path is a type for an HTTP path in an OpenAPI specification.
type Path string

// RequestBody is a struct representing the body of a request in an OpenAPI
// specification.
type RequestBody struct {
	Content  map[string]MediaType `json:"content"`
	Required bool                 `json:"required"`
}

// Response is a struct representing the response of an HTTP operation in an
// OpenAPI specification.
type Response struct {
	Description string               `json:"description"`
	Content     map[string]MediaType `json:"content"`
}

// ResourceID is a type for the ID of a response resource in an OpenAPI
// specification.
type ResourceID string

// Spec is a struct representing an OpenAPI specification.
type Spec struct {
	Components Components                       `json:"components"`
	Info       *Info                            `json:"info"`
	Paths      map[Path]map[HTTPVerb]*Operation `json:"paths"`
}

// StatusCode is a type for the response status code of an HTTP operation in an
// OpenAPI specification.
type StatusCode string

// UnrecognizedSchemaFields returns the sorted, de-duplicated names of any
// fields that appeared in the spec's schemas but that stripe-mock doesn't
// recognize and therefore ignored.
func (s *Spec) UnrecognizedSchemaFields() []string {
	seen := make(map[string]struct{})
	var walk func(schema *Schema)
	walk = func(schema *Schema) {
		if schema == nil {
			return
		}
		for _, field := range schema.unrecognizedFields {
			seen[field] = struct{}{}
		}
		for _, sub := range schema.AnyOf {
			walk(sub)
		}
		for _, sub := range schema.Properties {
			walk(sub)
		}
		walk(schema.Items)
		walk(schema.AdditionalProperties)
		if schema.XExpansionResources != nil {
			for _, sub := range schema.XExpansionResources.OneOf {
				walk(sub)
			}
		}
	}
	walkContent := func(content map[string]MediaType) {
		for _, mediaType := range content {
			walk(mediaType.Schema)
		}
	}

	for _, schema := range s.Components.Schemas {
		walk(schema)
	}
	for _, verbs := range s.Paths {
		for _, operation := range verbs {
			if operation == nil {
				continue
			}
			for _, param := range operation.Parameters {
				if param != nil {
					walk(param.Schema)
				}
			}
			if operation.RequestBody != nil {
				walkContent(operation.RequestBody.Content)
			}
			for _, response := range operation.Responses {
				walkContent(response.Content)
			}
		}
	}

	fields := make([]string, 0, len(seen))
	for field := range seen {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}
