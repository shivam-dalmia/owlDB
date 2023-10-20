// This file contains the implementation of the owlDB structure.
package owlDB

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/concurrentList"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/systemAccessor"
	subscribeabledocument "github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/subscribeable_document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

// Concrete implementation of the overarching system
type System struct {
	databases concurrentList.SkipList[string, *Database] // top level databases stored in system
	fac       subscribeabledocument.DocumentFactory      // factory for document creation
	schema    subscribeabledocument.SchemaValidator      // document schema
}

// System constructor
func NewSystem(databases concurrentList.SkipList[string, *Database], schema subscribeabledocument.SchemaValidator, fac subscribeabledocument.DocumentFactory) *System {
	s := System{databases: databases, fac: fac, schema: schema}
	return &s
}

// Creates a new database and stores it in system
func (s *System) CreateDatabase(name string) error {
	check := func(name string, currValue *Database, exists bool) (*Database, error) {
		if exists {
			return currValue, fmt.Errorf("unable to create database, %s already exists", name)
		} else {
			return NewDatabase(skiplist.New[string, document.Document](), s.schema, s.fac), nil
		}
	}
	_, err := s.databases.Upsert(name, check)
	return err
}

// Deletes a top-level database from the system
func (s *System) DeleteDatabase(name string) error {

	dat, waspresent := s.databases.Remove(name)
	if !waspresent {
		return fmt.Errorf("unable to remove database, %s not found", name)
	}
	results, _ := dat.documents.Query(context.Background(), "", "")
	for _, pair := range results {
		pair.Value.Delete()
	}
	return nil
}

// Retrieves a database (if it exists) from the system
func (s *System) GetDatabase(name string) (*Database, error) {
	value, exists := s.databases.Find(name)
	if !exists {
		return nil, errors.New("not found")
	}
	return value, nil
}

// Concrete implementation of a database
type Database struct {
	documents          concurrentList.SkipList[string, document.Document] // documents stored in database
	fac                subscribeabledocument.DocumentFactory              // factory for document creation
	subscriber         subscribeabledocument.SseSender                    // represents subscription to database
	subscriberInterval systemAccessor.Interval                            // interval of the subscription
	schema             subscribeabledocument.SchemaValidator              // document schema
}

// Database constructor
func NewDatabase(documents concurrentList.SkipList[string, document.Document], schema subscribeabledocument.SchemaValidator, fac subscribeabledocument.DocumentFactory) *Database {
	d := Database{documents: documents, fac: fac, schema: schema, subscriber: subscribeabledocument.NoSubscriber{}, subscriberInterval: systemAccessor.Interval{"", ""}}
	return &d
}

// Creates a new document and adds it to the database
func (d *Database) UpdateDocument(path string, name string, contents []byte, user string, timestamp int64) (bool, error) {
	// Validate document contents against JSON schema
	valid, err := d.schema.ValidateDocument(contents)
	if err != nil {
		slog.Error(err.Error())
	}
	if !valid {
		slog.Error("Document does not confrom to the JSON schema")
		return false, errors.New("document does not confrom to the JSON schema")
	}

	// check function for document
	check := func(name string, currValue document.Document, exists bool) (document.Document, error) {
		if exists {
			// update metadata
			if timestamp == 0 || currValue.GetMeta().LastModifiedAt == timestamp {
				currValue.SetContents(contents, user)
				return currValue, nil
			} else {
				return nil, fmt.Errorf("pre-condition timestamp %d doesn't match current timestamp %d", timestamp, currValue.GetMeta().LastModifiedAt)
			}
		} else {
			if timestamp == 0 {
				return d.fac.NewDocument(path, contents, user, d, d.schema), nil
			} else {
				return nil, fmt.Errorf("not found")
			}
		}
	}

	previouslyHere, err := d.documents.Upsert(name, check)
	if !previouslyHere && err == nil {
		doc, _ := d.documents.Find(name)
		doc.SendUpdateStatus()
	}
	// upsert document to skiplist
	if err != nil {
		_, previouslyHere = d.documents.Find(name)
	}

	return previouslyHere, err
}

func contains[V comparable](s []V, e V) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

// Deletes document from database
func (d *Database) DeleteDocument(name string) error {
	paths, _ := d.GetAllPathsInSubInterval()
	doc, waspresent := d.documents.Remove(name)
	if !waspresent {
		return fmt.Errorf("unable to remove document, %s not found", name)
	}
	if _, ok := paths[doc.GetRelativePath()]; ok {
		d.subscriber.SseSend("delete", []byte("\""+doc.GetRelativePath()+"\""))
	}
	doc.Delete()
	return nil
}

// Returns subscriber of database
func (d *Database) GetSubscriber() subscribeabledocument.SseSender {
	return d.subscriber
}

// Initializes an empty document
func (s *System) EmptyDoc() document.Document {
	return s.fac.NewDocument("", []byte(""), "", &Database{}, s.schema)
}

// Retrieves a document from the database
func (d *Database) GetDocument(name string) (document.Document, error) {
	value, ok := d.documents.Find(name)
	if !ok {
		return d.fac.NewDocument("", []byte("{}"), "", d, d.schema), errors.New("database not found")
	}
	return value, nil
}

// Retrieves all the documents of the database within an interval
func (d *Database) GetAllDocumentsInInterval(interval systemAccessor.Interval) ([]document.Document, error) {
	if d.documents == nil {
		return nil, fmt.Errorf("no documents")
	}
	docsWithNames, err := d.documents.Query(context.Background(), interval.L, interval.R)
	if err != nil {
		return nil, err
	}

	var docs []document.Document
	for doc := range docsWithNames {
		docs = append(docs, docsWithNames[doc].Value)
	}
	return docs, nil
}

// Retrieves all the documents of the database
func (d *Database) GetAllPathsInSubInterval() (map[string]struct{}, error) {
	docsWithNames, err := d.documents.Query(context.Background(), d.subscriberInterval.L, d.subscriberInterval.R)
	if err != nil {
		return nil, err
	}

	var docs map[string]struct{} = make(map[string]struct{})
	for doc := range docsWithNames {
		docs[docsWithNames[doc].Value.GetRelativePath()] = struct{}{}
	}
	return docs, nil
}

// Returns the number of documents in database
func (d *Database) NumDocs() int {
	docsWithNames, _ := d.documents.Query(context.Background(), "", "")
	return len(docsWithNames)
}

func (d *Database) SendUpdateStatus() {
	docs, _ := d.GetAllDocumentsInInterval(d.subscriberInterval)
	for _, doc := range docs {
		ret, err := json.Marshal(struct {
			Path string            `json:"path"`
			Doc  json.RawMessage   `json:"doc"`
			Meta document.Metadata `json:"meta"`
		}{doc.GetRelativePath(), doc.GetContents(), doc.GetMeta()})
		if err != nil {
			slog.Error(err.Error())
			return
		}
		d.subscriber.SseSend("update", ret)
	}
}

func (d *Database) Subscribe(subscriber subscribeabledocument.SseContext, interval systemAccessor.Interval) {
	sub := subscribeabledocument.Sub{Ctx: subscriber}
	d.subscriber = sub
	d.subscriberInterval = interval
	go func() {
		<-subscriber.Done()
		select {
		case <-d.subscriber.Context().Done():
			d.subscriber = subscribeabledocument.NoSubscriber{}
			d.subscriberInterval = systemAccessor.Interval{"", ""}
		default:
			return
		}

	}()
}
