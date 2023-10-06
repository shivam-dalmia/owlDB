// This file contains the implementation of the owlDB structure.
package owlDB

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/document"
)

// Interface that contains the ability to create new documents
type IDocumentFactory interface {
	NewDocument(string, []byte, string, document.SendUpdateStatuser) IDocument.IDocument
}

// Concrete implementation of the overarching system
type System struct {
	databases sync.Map /*[string]*database*/
	fac       IDocumentFactory
}

// System constructor
func NewSystem(fac IDocumentFactory) *System {
	s := System{fac: fac}
	return &s
}

// Creates a new database and stores it in system
func (s *System) CreateDatabase(name string) error {
	if _, ok := s.databases.Load(name); ok {
		return fmt.Errorf("unable to create database, %s already exists", name)
	}
	s.databases.Store(name, NewDatabase(s.fac))
	return nil
}

func (s *System) DeleteDatabase(name string) error {
	_, waspresent := s.databases.LoadAndDelete(name)
	if !waspresent {
		return fmt.Errorf("unable to remove database, %s not found", name)
	}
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
	documents          sync.Map /*[string]IDocument*/
	fac                IDocumentFactory
	subscriber         document.SseSender
	subscriberInterval ISystemAccessor.Interval
}

// Database constructor
func NewDatabase(fac IDocumentFactory) *Database {
	d := Database{fac: fac, subscriber: document.NoSubscriber{}}
	return &d
}

// Creates a new document and adds it to the database
func (d *Database) AddDocument(path string, name string, contents []byte, user string) (replaced bool) {
	if adoc, ok := d.documents.Load(name); ok {
		doc := adoc.(IDocument.IDocument)
		replaced = true
		doc.SetContents(contents, user)
	} else {
		doc := d.fac.NewDocument(path, contents, user, d)
		replaced = false
		d.documents.Store(name, doc)
	}
	return
}

func (d *Database) DeleteDocument(name string) error {
	doc, waspresent := d.documents.LoadAndDelete(name)
	if !waspresent {
		return fmt.Errorf("unable to remove document, %s not found", name)
	}
	doc.(IDocument.IDocument).Delete()
	return nil
}

// Initializes an empty document
func (s *System) EmptyDoc() IDocument.IDocument {
	return s.fac.NewDocument("", []byte(""), "", &Database{})
}

// Retrieves a document from the database
func (d *Database) GetDocument(name string) (IDocument.IDocument, error) {
	value, ok := d.documents.Load(name)
	if !ok {
		return d.fac.NewDocument("", []byte(""), "", d), errors.New("database not found")
	}
	return value.(IDocument.IDocument), nil
}

// Retrieves all the documents of the database
func (d *Database) GetAllDocumentsInInterval(interval ISystemAccessor.Interval) ([]IDocument.IDocument, error) {
	var docs []IDocument.IDocument
	d.documents.Range(func(key any, value any) bool {
		Kstr := key.(string)
		if (interval.L != "" && Kstr < interval.L) || (interval.R != "" && Kstr > interval.R) {
			return true
		}
		v := value.(IDocument.IDocument)
		docs = append(docs, v)
		return true
	})

	return docs, nil
}

func (d *Database) NumDocs() int {
	i := 0
	d.documents.Range(func(key any, value any) bool {
		i += 1
		return true
	})
	return i
}

func (d *Database) SendUpdateStatus() {
	docs, _ := d.GetAllDocumentsInInterval(d.subscriberInterval)
	for _, doc := range docs {
		ret, err := json.Marshal(struct {
			Path string             `json:"path"`
			Doc  json.RawMessage    `json:"doc"`
			Meta IDocument.Metadata `json:"meta"`
		}{doc.GetRelativePath(), doc.GetContents(), doc.GetMeta()})
		if err != nil {
			slog.Error(err.Error())
			return
		}
		d.subscriber.SseSend("update", ret)
	}
}

func (d *Database) Subscribe(subscriber document.SseContext, interval ISystemAccessor.Interval) {
	sub := document.Sub{subscriber}
	d.subscriber = sub
	d.subscriberInterval = interval
	go func() {
		<-subscriber.Done()
		select {
		case <-d.subscriber.Context().Done():
			d.subscriber = document.NoSubscriber{}
			d.subscriberInterval = ISystemAccessor.Interval{"", ""}
		default:
			return
		}

	}()
}
