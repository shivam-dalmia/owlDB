// This package contains the schema compiler and a validate method against a schema.
package jsonSchema

import (
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

// A concrete wrapper of a json Schema
type SchemaValidator struct {
	schema *jsonschema.Schema
}

// Compiles a schema and wraps it
func NewSchema(schemaFilename string) (*SchemaValidator, error) {
	// make sure filenames was received
	if schemaFilename == "" {
		return nil, errors.New("required to give a JSON schema file using flag -s")
	}

	// initialize compiler
	jsonCompiler := jsonschema.NewCompiler()

	// compile JSON schema
	schema, err := jsonCompiler.Compile(schemaFilename)
	if err != nil {
		return nil, errors.New("error with compiling")
	}

	return &SchemaValidator{schema: schema}, nil
}

// Validates data in the form of byte array against schema
func (s *SchemaValidator) ValidateDocument(data []byte) (bool, error) {
	// Unmarshal JSON data
	var d interface{}
	err := json.Unmarshal(data, &d)
	if err != nil {
		slog.Error("error when unmarshaling data")
		return false, errors.New("error when unmarshaling data")
	}

	// compare json data to the schema
	err = s.schema.Validate(d)
	if err != nil {
		slog.Error("validation error or data does not match schema")
		return false, errors.New("validation error or data does not match schema")
	}

	return true, nil
}
