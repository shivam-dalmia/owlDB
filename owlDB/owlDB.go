package owlDB

import (
	"errors"
	"fmt"
	"sync"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
)

type IDocumentFactory interface {
	NewDocument(string, []byte, string) IDocument.IDocument
}

type System struct {
	databases sync.Map /*[string]*database*/
	fac       IDocumentFactory
}

func NewSystem(fac IDocumentFactory) *System {
	s := System{fac: fac}
	return &s
}

func (s *System) CreateDatabase(name string) error {
	if _, ok := s.databases.Load(name); ok {
		return fmt.Errorf("unable to create database, %s already exists", name)
	}
	s.databases.Store(name, NewDatabase(s.fac))
	return nil
}

func (s *System) GetDatabase(name string) (*Database, error) {
	value, ok := s.databases.Load(name)
	if !ok {
		return nil, errors.New("database does not exist")
	}
	return value.(*Database), nil
}

type Database struct {
	documents sync.Map /*[string]IDocument*/
	fac       IDocumentFactory
}

func NewDatabase(fac IDocumentFactory) *Database {
	d := Database{fac: fac}
	return &d
}

func (d *Database) AddDocument(path string, name string, contents []byte, user string) (replaced bool) {
	doc := d.fac.NewDocument(path, contents, user)
	replaced = false
	if _, ok := d.documents.Load(name); ok {
		replaced = true
	}
	d.documents.Store(name, doc)
	return
}

func (s *System) EmptyDoc() IDocument.IDocument {
	return s.fac.NewDocument("", []byte(""), "")
}

func (d *Database) GetDocument(name string) (IDocument.IDocument, error) {
	value, ok := d.documents.Load(name)
	if !ok {
		return d.fac.NewDocument("", []byte(""), ""), errors.New("database not found")
	}
	return value.(IDocument.IDocument), nil
}

func (d *Database) GetAllDocuments() ([]IDocument.IDocument, error) {
	var docs []IDocument.IDocument
	d.documents.Range(func(key any, value any) bool {
		v := value.(IDocument.IDocument)
		docs = append(docs, v)
		return true
	})

	return docs, nil
}

type Collection struct {
	documents sync.Map /*[string]*document*/
}

// func (c *Collection) AddDocument(path string, name string, contents []byte, user string) {
// 	doc := NewDocument(path, contents, user)
// 	c.documents.Store(name, &doc)
// }

func (c *Collection) GetDocument(name string) (IDocument.IDocument, error) {
	value, ok := c.documents.Load(name)
	if !ok {
		return nil, errors.New("database not found")
	}
	return value.(IDocument.IDocument), nil
}
