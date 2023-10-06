// This file contains the implementation of the owlDB structure.
package owlDB

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/concurrentList"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

// Interface that contains the ability to create new documents
type IDocumentFactory interface {
	NewDocument(string, []byte, string) IDocument.IDocument
}

type schemaValidator interface {
	ValidateDocument(data []byte) (bool, error)
}

// Concrete implementation of the overarching system
type System struct {
	databases concurrentList.SkipList[string, Database]
	fac       IDocumentFactory
	schema    schemaValidator
}

// System constructor
func NewSystem(databases concurrentList.SkipList[string, Database], schema schemaValidator, fac IDocumentFactory) *System {
	s := System{databases: databases, fac: fac, schema: schema}
	return &s
}

// Creates a new database and stores it in system
func (s *System) CreateDatabase(name string) error {
	check := func(name string, currValue Database, exists bool) (Database, error) {
		if exists {
			return Database{}, fmt.Errorf("unable to create database, %s already exists", name)
		} else {
			return *NewDatabase(skiplist.New[string, IDocument.IDocument](), s.schema, s.fac), nil
		}
	}
	_, err := s.databases.Upsert(name, check)
	return err
}

// Retrieves a database (if it exists) from the system
func (s *System) GetDatabase(name string) (*Database, error) {
	value, exists := s.databases.Find(name)
	if !exists {
		return nil, errors.New("database does not exist")
	}
	return &value, nil
}

// Concrete implementation of a database
type Database struct {
	documents concurrentList.SkipList[string, IDocument.IDocument]
	fac       IDocumentFactory
	schema    schemaValidator
}

// Database constructor
func NewDatabase(documents concurrentList.SkipList[string, IDocument.IDocument], schema schemaValidator, fac IDocumentFactory) *Database {
	d := Database{documents: documents, fac: fac, schema: schema}
	return &d
}

// Creates a new document and adds it to the database
func (d *Database) AddDocument(path string, name string, contents []byte, user string) (bool, error) {
	// Validate document contents against JSON schema
	valid, err := d.schema.ValidateDocument(contents)
	if err != nil {
		slog.Error(err.Error())
	}
	if !valid {
		slog.Error("Document does not confrom to the JSON schema")
		return false, errors.New("document does not confrom to the JSON schema")
	}

	check := func(name string, currValue IDocument.IDocument, exists bool) (IDocument.IDocument, error) {
		if exists {
			return currValue, nil
		} else {
			return d.fac.NewDocument(path, contents, user), nil
		}
	}

	replaced, err := d.documents.Upsert(name, check)
	if err != nil {
		return false, err
	}
	return replaced, nil
}

// Initializes an empty document
func (s *System) EmptyDoc() IDocument.IDocument {
	return s.fac.NewDocument("", []byte(""), "")
}

// Retrieves a document from the database
func (d *Database) GetDocument(name string) (IDocument.IDocument, error) {
	value, ok := d.documents.Find(name)
	if !ok {
		return d.fac.NewDocument("", []byte("{}"), ""), errors.New("database not found")
	}
	return value, nil
}

// Retrieves all the documents of the database
func (d *Database) GetAllDocuments() ([]IDocument.IDocument, error) {
	docsWithNames, err := d.documents.Query(context.TODO(), "", "")
	if err != nil {
		return nil, err
	}

	var docs []IDocument.IDocument
	for doc := range docsWithNames {
		docs = append(docs, docsWithNames[doc].Value)
	}
	return docs, nil
}
