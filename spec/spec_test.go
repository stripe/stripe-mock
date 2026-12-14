package spec

import (
	"encoding/json"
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
		"minimum": 0,
		"exclusiveMinimum": true,
		"maximum": 100,
		"exclusiveMaximum": false,
		"multipleOf": 0.01
	}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.NoError(t, err)
	assert.Equal(t, "number", schema.Type)
}

func TestUnmarshal_UnsupportedField(t *testing.T) {
	// We don't support 'const'
	data := []byte(`{const: "hello"}`)
	var schema Schema
	err := json.Unmarshal(data, &schema)
	assert.Error(t, err)
}
