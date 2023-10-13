package jsonSchema

import (
	"encoding/json"
	"testing"
)

// test that a valid schema with valid path successfully compiles
func TestNewSchema(t *testing.T) {
	_, err := NewSchema("./schemas/schema1.json")
	if err != nil {
		t.Error(err)
	}
}

// test when invalid path to schema file (compilation error)
func TestBadPathSchema(t *testing.T) {
	_, err := NewSchema("./schema/schema4.json")
	if err == nil {
		t.Error(err)
	}
}

// test when no schema filename or empty string is given
func TestNoSchemaFilename(t *testing.T) {
	_, err := NewSchema("")
	if err == nil {
		t.Error(err)
	}
}

// test invalid contents against a schema
func TestInvalidValidate(t *testing.T) {
	schema2, err := NewSchema("./schemas/schema2.json")
	if err != nil {
		t.Error(err)
	}

	contents, err := json.Marshal("invalid contents")
	if err != nil {
		t.Error(err)
	}

	// checks that does not pass validation
	valid, err := schema2.ValidateDocument(contents)
	if valid {
		t.Error(err)
	}
}

// test valid contents against a schema
func TestValidValidate(t *testing.T) {
	schema, err := NewSchema("./schemas/schemaEmpty.json")
	if err != nil {
		t.Error(err)
	}

	contents, err := json.Marshal("valid contents")
	if err != nil {
		t.Error(err)
	}

	// checks validation passes
	valid, err := schema.ValidateDocument(contents)
	if !valid {
		t.Error(err)
	}
}

// test that unmarshaling nil does not work
func TestValidateNil(t *testing.T) {
	schema4, err := NewSchema("./schemas/schema4.json")
	if err != nil {
		t.Error(err)
	}

	// cannot validate nil
	_, err = schema4.ValidateDocument(nil)
	if err == nil {
		t.Error(err)
	}
}
