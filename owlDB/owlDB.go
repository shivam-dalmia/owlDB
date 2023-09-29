// This file contains the implementation of the owlDB structure.
package owlDB

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonSchema"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// Interface that contains the ability to create new documents
type IDocumentFactory interface {
	NewDocument(string, []byte, string) IDocument.IDocument
}

// Concrete implementation of the overarching system
type System struct {
	databases sync.Map /*[string]*database*/
	fac       IDocumentFactory
	schema    *jsonschema.Schema
}

// System constructor
func NewSystem(schema *jsonschema.Schema, fac IDocumentFactory) *System {
	s := System{fac: fac, schema: schema}
	return &s
}

// Creates a new database and stores it in system
func (s *System) CreateDatabase(name string) error {
	if _, ok := s.databases.Load(name); ok {
		return fmt.Errorf("unable to create database, %s already exists", name)
	}
	s.databases.Store(name, NewDatabase(s.schema, s.fac))
	return nil
}

// Retrieves a database (if it exists) from the system
func (s *System) GetDatabase(name string) (*Database, error) {
	value, ok := s.databases.Load(name)
	if !ok {
		return nil, errors.New("database does not exist")
	}
	return value.(*Database), nil
}

// Concrete implementation of a database
type Database struct {
	documents sync.Map /*[string]IDocument*/
	fac       IDocumentFactory
	schema    *jsonschema.Schema
}

// Database constructor
func NewDatabase(schema *jsonschema.Schema, fac IDocumentFactory) *Database {
	d := Database{fac: fac, schema: schema}
	return &d
}

// Creates a new document and adds it to the database
func (d *Database) AddDocument(path string, name string, contents []byte, user string) (bool, error) {
	// Validate document contents against JSON schema
	valid, err := jsonSchema.ValidateDocument(d.schema, contents)
	if err != nil {
		slog.Error(err.Error())
	}
	if !valid {
		slog.Error("Document does not confrom to the JSON schema")
		return false, errors.New("document does not confrom to the JSON schema")
	}

	doc := d.fac.NewDocument(path, contents, user)

	replaced := false
	if _, ok := d.documents.Load(name); ok {
		replaced = true
	}
	d.documents.Store(name, doc)
	return replaced, nil
}

// Initializes an empty document
func (s *System) EmptyDoc() IDocument.IDocument {
	return s.fac.NewDocument("", []byte(""), "")
}

// Retrieves a document from the database
func (d *Database) GetDocument(name string) (IDocument.IDocument, error) {
	value, ok := d.documents.Load(name)
	if !ok {
		return d.fac.NewDocument("", []byte("{}"), ""), errors.New("database not found")
	}
	return value.(IDocument.IDocument), nil
}

// Retrieves all the documents of the database
func (d *Database) GetAllDocuments() ([]IDocument.IDocument, error) {
	var docs []IDocument.IDocument
	d.documents.Range(func(key any, value any) bool {
		v := value.(IDocument.IDocument)
		docs = append(docs, v)
		return true
	})

	return docs, nil
}

// Concrete implementation of a collection
type Collection struct {
	documents sync.Map /*[string]*document*/
}

// Creates a new document and adds it to the collection
// func (c *Collection) AddDocument(path string, name string, contents []byte, user string) {
// 	doc := NewDocument(path, contents, user)
// 	c.documents.Store(name, &doc)
// }

// Retrieves a document from the collection
func (c *Collection) GetDocument(name string) (IDocument.IDocument, error) {
	value, ok := c.documents.Load(name)
	if !ok {
		return nil, errors.New("database not found")
	}
	return value.(IDocument.IDocument), nil
}
