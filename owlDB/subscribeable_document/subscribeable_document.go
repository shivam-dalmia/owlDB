// This file contains the concrete implementation of a document.
package subscribeabledocument

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/concurrentList"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/systemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

// Interface that contains the ability to validate against a schema
type SchemaValidator interface {
	ValidateDocument(data []byte) (bool, error)
}

type DocumentFactoryFunc func(string, []byte, string, Parent, SchemaValidator) document.Document

func (d DocumentFactoryFunc) NewDocument(path string, contents []byte, user string, parent Parent, schema SchemaValidator) document.Document {
	return d(path, contents, user, parent, schema)
}

// Concrete implementation of initializing a document
func MakeDocument(path string, contents []byte, user string, parent Parent, schema SchemaValidator) document.Document {
	var doc SubscribableDocument
	doc.subscriber = NoSubscriber{}
	doc.schema = schema
	doc.parent = parent
	doc.collections = skiplist.New[string, *Collection]()
	doc.SetRelativePath(path)
	doc.SetInitialMeta(user)
	doc.contents = contents
	return &doc
}

// Interface that contains the ability to create new documents
type DocumentFactory interface {
	NewDocument(string, []byte, string, Parent, SchemaValidator) document.Document
}

type Parent interface {
	GetSubscriber() SseSender
	GetAllPathsInSubInterval() (map[string]struct{}, error)
}

type SseContext interface {
	http.ResponseWriter
	http.Flusher
	context.Context
}

type SseSender interface {
	SseSend(event string, data []byte)
	Context() context.Context
}

type NoSubscriber struct{}

func (n NoSubscriber) SseSend(event string, data []byte) {}
func (n NoSubscriber) Context() context.Context          { return context.Background() }

type Sub struct {
	Ctx SseContext
}

func (s Sub) SseSend(event string, data []byte) {
	// Create event
	var evt bytes.Buffer
	evt.WriteString(fmt.Sprintf("event: %s\ndata: %s\nid: %d\n\n", event, string(data), time.Now().UnixMilli()))

	// Send event
	s.Ctx.Write(evt.Bytes())
	s.Ctx.Flush()
}

func (s Sub) Context() context.Context {
	return s.Ctx
}

// Concrete implementation of a document and its components
type SubscribableDocument struct {
	relativePath string
	metadata     document.Metadata
	contents     json.RawMessage
	collections  concurrentList.SkipList[string, *Collection]
	subscriber   SseSender
	parent       Parent
	schema       SchemaValidator
}

func (d *SubscribableDocument) Subscribe(subscriber SseContext) {
	sub := Sub{subscriber}
	d.subscriber = sub
	go func() {
		<-subscriber.Done()
		select {
		case <-d.subscriber.Context().Done():
			d.subscriber = NoSubscriber{}
		default:
			return
		}

	}()
}

func (d *SubscribableDocument) Delete() {
	d.subscriber.SseSend("delete", []byte("\""+d.relativePath+"\""))
}

func (d *SubscribableDocument) connClosed() {
	d.subscriber = NoSubscriber{}
}

// gets the path to the document
func (d *SubscribableDocument) GetRelativePath() string {
	return d.relativePath
}

// gets the contents stored in the document
func (d *SubscribableDocument) GetContents() json.RawMessage {
	return d.contents
}

// gets the document's metadata
func (d *SubscribableDocument) GetMeta() document.Metadata {
	return d.metadata
}

// sets the document's metadata
func (d *SubscribableDocument) SetInitialMeta(user string) {
	d.metadata.CreatedBy = user
	d.metadata.CreatedAt = time.Now().UnixMilli()
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()
}

// sets the contents stored in the document
func (d *SubscribableDocument) SetContents(contents []byte, user string) {
	// update Metadata
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()

	d.contents = contents
	d.SendUpdateStatus()
}

func (d *SubscribableDocument) SendUpdateStatus() {
	// if the get succeeded we build the response
	ret, err := json.Marshal(struct {
		Path string            `json:"path"`
		Doc  json.RawMessage   `json:"doc"`
		Meta document.Metadata `json:"meta"`
	}{d.GetRelativePath(), d.GetContents(), d.GetMeta()})
	if err != nil {
		slog.Error(err.Error(), "contents", d.GetContents())
		return
	}
	d.subscriber.SseSend("update", ret)
	paths, _ := d.parent.GetAllPathsInSubInterval()
	if _, ok := paths[d.GetRelativePath()]; ok {
		d.parent.GetSubscriber().SseSend("update", ret)
	}
}

// Sets the path to the document
func (d *SubscribableDocument) SetRelativePath(path string) {
	// update Metadata

	d.relativePath = path
}

// Sets all of collections stored in document
func (d *SubscribableDocument) SetCollections(skipList concurrentList.SkipList[string, *Collection]) {
	d.collections = skipList
}

// Gets a collection stored in a document
func (d *SubscribableDocument) GetCollection(name string) (*Collection, error) {
	value, exists := d.collections.Find(name)
	if !exists {
		return nil, errors.New("collection not found")
	}
	return value, nil
}

// Creates a collection to be put in a document
func (d *SubscribableDocument) CreateCollection(name string) (bool, error) {
	check := func(name string, currValue *Collection, exists bool) (*Collection, error) {
		if exists {
			return &Collection{}, fmt.Errorf("unable to create collection, %s already exists", name)
		} else {
			return &Collection{skiplist.New[string, document.Document](), DocumentFactoryFunc(MakeDocument), NoSubscriber{}, systemAccessor.Interval{}, d.schema}, nil
		}
	}
	return d.collections.Upsert(name, check)
}

// Deletes a collection from a document
func (d *SubscribableDocument) DeleteCollection(name string) error {
	col, waspresent := d.collections.Remove(name)
	if !waspresent {
		return fmt.Errorf("unable to remove document, %s not found", name)
	}
	results, _ := col.documents.Query(context.Background(), "", "")
	for _, pair := range results {
		pair.Value.Delete()
	}
	return nil
}

// Concrete implementation of a collection
type Collection struct {
	documents          concurrentList.SkipList[string, document.Document]
	fac                DocumentFactory
	subscriber         SseSender
	subscriberInterval systemAccessor.Interval
	schema             SchemaValidator
}

// Constructor for a collection
func NewCollection(fac DocumentFactory, schema SchemaValidator) *Collection {
	d := Collection{fac: fac, schema: schema}
	return &d
}

// Updates a Document in Collection
func (c *Collection) UpdateDocument(path string, name string, contents []byte, user string, timestamp int64) (replaced bool, err error) {

	// Validate document contents against JSON schema
	valid, err := c.schema.ValidateDocument(contents)
	if err != nil {
		slog.Error(err.Error())
	}
	if !valid {
		slog.Error("Document does not confrom to the JSON schema")
		return false, errors.New("document does not confrom to the JSON schema")
	}

	// check function for document nodes in skiplist
	check := func(name string, currValue document.Document, exists bool) (document.Document, error) {
		if exists {
			if timestamp == 0 || currValue.GetMeta().LastModifiedAt == timestamp {
				currValue.SetContents(contents, user)
				return currValue, nil
			} else {
				return nil, fmt.Errorf("pre-condition timestamp %d doesn't match current timestamp %d", timestamp, currValue.GetMeta().LastModifiedAt)
			}
		} else {
			if timestamp == 0 {
				return c.fac.NewDocument(path, contents, user, c, c.schema), nil
			} else {
				return nil, fmt.Errorf("not found")
			}
		}
	}

	previouslyHere, err := c.documents.Upsert(name, check)
	if !previouslyHere && err == nil {
		doc, _ := c.documents.Find(name)
		doc.SendUpdateStatus()
	}
	if err != nil {
		_, previouslyHere = c.documents.Find(name)
	}
	return previouslyHere, err
}

// Deletes a document from a collection
func (c *Collection) DeleteDocument(name string) error {
	paths, _ := c.GetAllPathsInSubInterval()
	doc, waspresent := c.documents.Remove(name)
	if !waspresent {
		return fmt.Errorf("unable to remove document, %s not found", name)
	}

	if _, ok := paths[doc.GetRelativePath()]; ok {
		c.subscriber.SseSend("delete", []byte("\""+doc.GetRelativePath()+"\""))
	}
	doc.Delete()
	return nil
}

// Gets a document from a collection
func (c *Collection) GetDocument(name string) (document.Document, error) {
	value, exists := c.documents.Find(name)
	if !exists {
		return nil, errors.New("document not found")
	}
	return value, nil
}

// Retrieves all the documents of the database
func (c *Collection) GetAllDocumentsInInterval(interval systemAccessor.Interval) ([]document.Document, error) {
	docsWithNames, err := c.documents.Query(context.Background(), interval.L, interval.R)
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
func (c *Collection) GetAllPathsInSubInterval() (map[string]struct{}, error) {
	docsWithNames, err := c.documents.Query(context.Background(), c.subscriberInterval.L, c.subscriberInterval.R)
	if err != nil {
		return nil, err
	}

	var docs map[string]struct{} = make(map[string]struct{})
	for doc := range docsWithNames {
		docs[docsWithNames[doc].Value.GetRelativePath()] = struct{}{}
	}
	return docs, nil
}

// Gets the number of documents in a collection
func (c *Collection) NumDocs() int {
	docsWithNames, _ := c.documents.Query(context.Background(), "", "")
	return len(docsWithNames)
}

func (c *Collection) SendUpdateStatus() {

	docs, _ := c.GetAllDocumentsInInterval(c.subscriberInterval)
	for _, d := range docs {
		ret, err := json.Marshal(struct {
			Path string            `json:"path"`
			Doc  json.RawMessage   `json:"doc"`
			Meta document.Metadata `json:"meta"`
		}{d.GetRelativePath(), d.GetContents(), d.GetMeta()})
		if err != nil {
			slog.Error(err.Error())
			return
		}
		c.subscriber.SseSend("update", ret)
	}
}

func (c *Collection) GetSubscriber() SseSender {
	return c.subscriber
}

func (c *Collection) Subscribe(subscriber SseContext, interval systemAccessor.Interval) {
	sub := Sub{subscriber}
	c.subscriber = sub
	c.subscriberInterval = interval
	go func() {
		<-subscriber.Done()
		select {
		case <-c.subscriber.Context().Done():
			c.subscriber = NoSubscriber{}
			c.subscriberInterval = systemAccessor.Interval{}
		default:
			return
		}

	}()
}
