package spec

import (
	"encoding/json"
	"fmt"
	"testing"

	assert "github.com/stretchr/testify/require"
)

func TestUnmarshal_Simple(t *testing.T) {
	data := []byte(`{"type": "string"}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "string", schema.Type)
}

func TestUnmarshal_ObjectWithAdditionalProperties(t *testing.T) {
	data := []byte(`{
		"type": "object",
		"additionalProperties": {
			"properties": {
				"prop": {
					"type": "number"
				}
			},
			"type": "object"
		}
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "object", schema.Type)
	assert.True(t, schema.AdditionalPropertiesAllowed)
	assert.Equal(t, "object", schema.AdditionalProperties.Type)
	assert.Equal(t, 1, len(schema.AdditionalProperties.Properties))
}

func TestUnmarshal_ObjectWithAdditionalPropertiesFalse(t *testing.T) {
	data := []byte(`{
		"type": "object",
		"additionalProperties": false
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "object", schema.Type)
	assert.False(t, schema.AdditionalPropertiesAllowed)
	assert.Nil(t, schema.AdditionalProperties)
}

func TestUnmarshal_ObjectWithAdditionalPropertiesDefault(t *testing.T) {
	data := []byte(`{
		"type": "object"
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "object", schema.Type)
	assert.True(t, schema.AdditionalPropertiesAllowed)
	assert.Nil(t, schema.AdditionalProperties)
}

func TestUnmarshal_ArrayWithSizeBounds(t *testing.T) {
	data := []byte(`{
		"type": "array",
		"items": {"type": "string"},
		"maxItems": 10,
		"minItems": 1
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "array", schema.Type)
	assert.Equal(t, "string", schema.Items.Type)
}

func TestUnmarshal_ObjectWithSizeBounds(t *testing.T) {
	data := []byte(`{
		"type": "object",
		"additionalProperties": {"type": "string"},
		"maxProperties": 250,
		"minProperties": 1
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "object", schema.Type)
	assert.Equal(t, "string", schema.AdditionalProperties.Type)
}

func TestUnmarshal_StringWithLengthBounds(t *testing.T) {
	data := []byte(`{
		"type": "string",
		"maxLength": 63,
		"minLength": 8
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "string", schema.Type)
	assert.Equal(t, 63, schema.MaxLength)
}

func TestUnmarshal_NumberWithBounds(t *testing.T) {
	data := []byte(`{
		"type": "number",
		"minimum": 0.01,
		"maximum": 100
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "number", schema.Type)
}

func TestUnmarshal_UnsupportedField(t *testing.T) {
	// We don't support 'const', and ignoring it would change the schema's
	// meaning, so it's an error.
	data := []byte(`{"const": "hello"}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.EqualError(t, err, "unsupported field in JSON schema: 'const'")
}

func TestUnmarshal_UnsupportedFieldsAreErrors(t *testing.T) {
	for _, field := range unsupportedSchemaFields {
		t.Run(field, func(t *testing.T) {
			data := []byte(fmt.Sprintf(`{"type": "object", %q: {}}`, field))
			var schema Schema
			err := json.Unmarshal(data, &schema)
			assert.EqualError(t, err,
				fmt.Sprintf("unsupported field in JSON schema: '%s'", field))
		})
	}
}

func TestUnmarshal_UnrecognizedField(t *testing.T) {
	data := []byte(`{
		"type": "string",
		"someNewKeyword": true
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "string", schema.Type)
	assert.Equal(t, []string{"someNewKeyword"}, schema.unrecognizedFields)
}

func TestUnmarshal_VendorExtension(t *testing.T) {
	data := []byte(`{
		"type": "string",
		"x-someNewExtension": {"foo": "bar"}
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "string", schema.Type)
	assert.Empty(t, schema.unrecognizedFields)
}

func TestSpec_UnrecognizedSchemaFields(t *testing.T) {
	data := []byte(`{
		"components": {
			"schemas": {
				"thing": {
					"type": "object",
					"properties": {
						"list": {"type": "array", "items": {"type": "string", "aaa": 1}},
						"map": {"type": "object", "additionalProperties": {"type": "string", "bbb": 1}},
						"either": {"anyOf": [{"type": "string", "ccc": 1}]}
					}
				}
			}
		},
		"paths": {
			"/v1/things": {
				"post": {
					"parameters": [{"in": "query", "name": "p", "schema": {"type": "string", "ddd": 1}}],
					"requestBody": {"content": {"application/x-www-form-urlencoded": {"schema": {"type": "object", "eee": 1}}}},
					"responses": {"200": {"content": {"application/json": {"schema": {"type": "object", "aaa": 1}}}}}
				}
			}
		}
	}`)
	var spec Spec
	err := json.Unmarshal(data, &spec)
	assert.NoError(t, err)
	assert.Equal(t, []string{"aaa", "bbb", "ccc", "ddd", "eee"}, spec.UnrecognizedSchemaFields())
}
