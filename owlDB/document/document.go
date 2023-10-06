// This file contains the concrete implementation of a document.
package document

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/concurrentList"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

type DocumentFactoryFunc func(string, []byte, string, SendUpdateStatuser) IDocument.IDocument

func (d DocumentFactoryFunc) NewDocument(path string, contents []byte, user string, parent SendUpdateStatuser) IDocument.IDocument {
	return d(path, contents, user, parent)
}

func MakeDocument(path string, contents []byte, user string, parent SendUpdateStatuser) IDocument.IDocument {
	var doc Document
	doc.subscriber = NoSubscriber{}
	doc.parent = parent
	doc.SetRelativePath(path, user)
	doc.SetContents(contents, user)
	return &doc
}

// Interface that contains the ability to create new documents
type IDocumentFactory interface {
	NewDocument(string, []byte, string, SendUpdateStatuser) IDocument.IDocument
}

type SendUpdateStatuser interface {
	SendUpdateStatus()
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

	slog.Info("Sending sse")

	// Send event
	s.Ctx.Write(evt.Bytes())
	s.Ctx.Flush()
}

func (s Sub) Context() context.Context {
	return s.Ctx
}

// Concrete implementation of a document and its components
type Document struct {
	relativePath string
	metadata     IDocument.Metadata
	contents     json.RawMessage
	collections  concurrentList.SkipList[string, Collection]
	subscriber   SseSender
	parent       SendUpdateStatuser
	sync.RWMutex
}

func (d *Document) Subscribe(subscriber SseContext) {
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

func (d *Document) Delete() {
	d.subscriber.SseSend("delete", []byte("\""+d.relativePath+"\""))
	d.parent.SendUpdateStatus()
}

func (d *Document) connClosed() {
	d.subscriber = NoSubscriber{}
}

// gets the path to the document
func (d *Document) GetRelativePath() string {
	d.RLock()
	defer d.RUnlock()
	return d.relativePath
}

// gets the contents stored in the document
func (d *Document) GetContents() json.RawMessage {
	d.RLock()
	defer d.RUnlock()
	return d.contents
}

// gets the document's metadata
func (d *Document) GetMeta() IDocument.Metadata {
	d.RLock()
	defer d.RUnlock()
	return d.metadata
}

// sets the document's metadata
func (d *Document) SetInitialMeta(user string) {
	d.metadata.CreatedBy = user
	d.metadata.CreatedAt = time.Now().UnixMilli()
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()
}

// sets the contents stored in the document
func (d *Document) SetContents(contents []byte, user string) {
	d.Lock()
	// update Metadata
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()

	d.contents = contents
	d.Unlock()
	d.SendUpdateStatus()
	d.parent.SendUpdateStatus()
}

func (d *Document) SendUpdateStatus() {
	// if the get succeeded we build the response
	ret, err := json.Marshal(struct {
		Path string             `json:"path"`
		Doc  json.RawMessage    `json:"doc"`
		Meta IDocument.Metadata `json:"meta"`
	}{d.GetRelativePath(), d.GetContents(), d.GetMeta()})
	if err != nil {
		slog.Error(err.Error(), "contents", d.GetContents())
		return
	}
	slog.Info("Updating", "doc", d.relativePath)
	d.subscriber.SseSend("update", ret)
}

// sets the path to the document
func (d *Document) SetRelativePath(path string, user string) {
	d.Lock()
	defer d.Unlock()
	// update Metadata
	d.metadata.CreatedBy = user
	d.metadata.CreatedAt = time.Now().UnixMilli()
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()

	d.relativePath = path
}

func (d *Document) SetCollections(skipList concurrentList.SkipList[string, Collection]) {
	d.collections = skipList
}

func (d *Document) GetCollection(name string) (*Collection, error) {
	value, exists := d.collections.Find(name)
	if !exists {
		return nil, errors.New("collection not found")
	}
	return &value, nil
}

func (d *Document) CreateCollection(name string) (bool, error) {
	check := func(name string, currValue Collection, exists bool) (Collection, error) {
		if exists {
			return Collection{}, fmt.Errorf("unable to create database, %s already exists", name)
		} else {
			return Collection{skiplist.New[string, IDocument.IDocument]()}, nil
		}
	}
	return d.collections.Upsert(name, check)
}

type Collection struct {
	documents  concurrentList.SkipList[string, IDocument.IDocument]
	fac        IDocumentFactory
	subscriber SseSender
	interval   ISystemAccessor.Interval
}

func NewCollection(fac IDocumentFactory) *Collection {
	d := Collection{fac: fac}
	return &d
}

func (c *Collection) AddDocument(path string, name string, contents []byte, user string) (replaced bool) {

	if adoc, ok := c.documents.Load(name); ok {
		doc := adoc.(IDocument.IDocument)
		replaced = true
		doc.SetContents(contents, user)
	} else {
		doc := c.fac.NewDocument(path, contents, user, c)
		replaced = false
		c.documents.Store(name, doc)
	}
	return
}

func (c *Collection) DeleteDocument(name string) error {
	doc, waspresent := c.documents.LoadAndDelete(name)
	if !waspresent {
		return fmt.Errorf("unable to remove document, %s not found", name)
	}
	doc.(IDocument.IDocument).Delete()
	return nil
}

func (c *Collection) GetDocument(name string) (IDocument.IDocument, error) {
	value, exists := c.documents.Find(name)
	if !exists {
		return nil, errors.New("document not found")
	}
	return value, nil
}

// Retrieves all the documents of the database
func (c *Collection) GetAllDocumentsInInterval(interval ISystemAccessor.Interval) ([]IDocument.IDocument, error) {
	var docs []IDocument.IDocument
	c.documents.Range(func(key any, value any) bool {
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

func (c *Collection) NumDocs() int {
	i := 0
	c.documents.Range(func(key any, value any) bool {
		i += 1
		return true
	})
	return i
}

func (c *Collection) SendUpdateStatus() {
	docs, _ := c.GetAllDocumentsInInterval(c.interval)
	for _, d := range docs {
		ret, err := json.Marshal(struct {
			Path string             `json:"path"`
			Doc  json.RawMessage    `json:"doc"`
			Meta IDocument.Metadata `json:"meta"`
		}{d.GetRelativePath(), d.GetContents(), d.GetMeta()})
		if err != nil {
			slog.Error(err.Error())
			return
		}
		c.subscriber.SseSend("update", ret)
	}
}

func (c *Collection) Subscribe(subscriber SseContext, interval ISystemAccessor.Interval) {
	sub := Sub{subscriber}
	c.subscriber = sub
	c.interval = interval
	go func() {
		<-subscriber.Done()
		select {
		case <-c.subscriber.Context().Done():
			c.subscriber = NoSubscriber{}
			c.interval = ISystemAccessor.Interval{}
		default:
			return
		}

	}()
}

// Retrieves all the documents of the database
func (c *Collection) GetAllDocumentsInInterval(interval ISystemAccessor.Interval) ([]IDocument.IDocument, error) {
	var docs []IDocument.IDocument
	c.documents.Range(func(key any, value any) bool {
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

func (c *Collection) NumDocs() int {
	i := 0
	c.documents.Range(func(key any, value any) bool {
		i += 1
		return true
	})
	return i
}

func (c *Collection) SendUpdateStatus() {
	docs, _ := c.GetAllDocumentsInInterval(c.interval)
	for _, d := range docs {
		ret, err := json.Marshal(struct {
			Path string             `json:"path"`
			Doc  json.RawMessage    `json:"doc"`
			Meta IDocument.Metadata `json:"meta"`
		}{d.GetRelativePath(), d.GetContents(), d.GetMeta()})
		if err != nil {
			slog.Error(err.Error())
			return
		}
		c.subscriber.SseSend("update", ret)
	}
}

func (c *Collection) Subscribe(subscriber SseContext, interval ISystemAccessor.Interval) {
	sub := Sub{subscriber}
	c.subscriber = sub
	c.interval = interval
	go func() {
		<-subscriber.Done()
		select {
		case <-c.subscriber.Context().Done():
			c.subscriber = NoSubscriber{}
			c.interval = ISystemAccessor.Interval{}
		default:
			return
		}

	}()
}
