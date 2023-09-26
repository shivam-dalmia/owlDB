// This file contains the concrete implementation of a document.
package document

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
)

// Concrete implementation of a document and its components
type Document struct {
	relativePath string
	metadata     IDocument.Metadata
	contents     json.RawMessage
	collections  sync.Map /*[string]*collection*/
}

// gets the path to the document
func (d *Document) GetRelativePath() string {
	return d.relativePath
}

// gets the contents stored in the document
func (d *Document) GetContents() json.RawMessage {
	return d.contents
}

// gets the document's metadata
func (d *Document) GetMeta() IDocument.Metadata {
	return d.metadata
}

// sets the contents stored in the document
func (d *Document) SetContents(contents []byte, user string) {
	// update Metadata
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()

	d.contents = contents
}

// sets the path to the document
func (d *Document) SetRelativePath(path string, user string) {
	// update Metadata
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()

	d.relativePath = path
}
func (d *Document) GetCollection(name string) (*Collection, error) {
	value, ok := d.collections.Load(name)
	if !ok {
		return nil, errors.New("collection not found")
	}
	return value.(*Collection), nil
}

func (d *Document) CreateCollection(name string) {
	d.collections.Store(name, &Collection{})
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
