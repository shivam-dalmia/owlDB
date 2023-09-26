package jsonSchema

import (
	"encoding/json"
	"log/slog"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

func NewSchema(schemaFilename string) *jsonschema.Schema {
	// make sure filenames was received
	if schemaFilename == "" {
		slog.Error("required to give a JSON schema file using flag -s")
		return nil
	}

	// initialize compiler
	jsonCompiler := jsonschema.NewCompiler()

	// compile JSON schema
	schema, err := jsonCompiler.Compile(schemaFilename)
	if err != nil {
		slog.Error("error with compiling")
		return nil
	}

	return schema
}

func ValidateDocument(schema *jsonschema.Schema, data []byte) (bool, error) {
	// Unmarshal JSON data
	var d interface{}
	err := json.Unmarshal(data, &d)
	if err != nil {
		slog.Error("errow when unmarshaling data")
		return false, err
	}

	// compare json data to the schema
	err = schema.Validate(d)
	if err != nil {
		slog.Error("Validation error or data does not match schema")
		return false, err
	}

	return true, nil
}
