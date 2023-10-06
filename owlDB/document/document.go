// This file contains the concrete implementation of a document.
package document

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/concurrentList"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

// Concrete implementation of a document and its components
type Document struct {
	relativePath string
	metadata     IDocument.Metadata
	contents     json.RawMessage
	collections  concurrentList.SkipList[string, Collection]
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

// sets the document's metadata
func (d *Document) SetInitialMeta(user string) {
	d.metadata.CreatedBy = user
	d.metadata.CreatedAt = time.Now().UnixMilli()
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()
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
	documents concurrentList.SkipList[string, IDocument.IDocument]
}

// func (c *Collection) AddDocument(path string, name string, contents []byte, user string) {
// 	doc := NewDocument(path, contents, user)
// 	c.documents.Store(name, &doc)
// }

func (c *Collection) GetDocument(name string) (IDocument.IDocument, error) {
	value, exists := c.documents.Find(name)
	if !exists {
		return nil, errors.New("document not found")
	}
	return value, nil
}
