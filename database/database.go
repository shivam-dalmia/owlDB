package database

import (
	"errors"
	"sync"
	"time"
)

type System struct {
	databases sync.Map /*[string]*database*/
}

func (s *System) createDatabase(name string) {
	s.databases.Store(name, &database{})
}

func (s *System) getDatabase(name string) (*database, error) {
	value, ok := s.databases.Load(name)
	if !ok {
		return &database{}, errors.New("database not found")
	}
	return value.(*database), nil
}

type database struct {
	documents sync.Map /*[string]*document*/
}

func newDocument(contents []byte, user string) document {
	return document{metadata: Metadata{
		createdBy:      user,
		createdAt:      time.Now().UnixMilli(),
		lastModifiedBy: user,
		lastModifiedAt: time.Now().UnixMilli(),
	},
		contents: contents,
	}
}

func (d *database) addDocument(name string, contents []byte, user string) {
	doc := newDocument(contents, user)
	d.documents.Store(name, &doc)
}

func (d *database) getDocument(name string) (*document, error) {
	value, ok := d.documents.Load(name)
	if !ok {
		return &document{}, errors.New("database not found")
	}
	return value.(*document), nil
}

type Metadata struct {
	createdBy      string
	createdAt      int64
	lastModifiedBy string
	lastModifiedAt int64
}

type document struct {
	metadata    Metadata
	contents    []byte
	collections sync.Map /*[string]*collection*/
}

func (d *document) setContents(contents []byte, user string) {
	d.metadata.lastModifiedBy = user
	d.metadata.lastModifiedAt = time.Now().UnixMilli()
	d.contents = contents
}

func (d *document) getContents() []byte {
	return d.contents
}
func (d *document) getMeta() Metadata {
	return d.metadata
}

func (d *document) getCollection(name string) (*collection, error) {
	value, ok := d.collections.Load(name)
	if !ok {
		return &collection{}, errors.New("collection not found")
	}
	return value.(*collection), nil
}

func (d *document) createCollection(name string) {
	d.collections.Store(name, &collection{})
}

type collection struct {
	documents sync.Map /*[string]*document*/
}

func (c *collection) addDocument(name string, contents []byte, user string) {
	doc := newDocument(contents, user)
	c.documents.Store(name, &doc)
}

func (c *collection) getDocument(name string) (*document, error) {
	value, ok := c.documents.Load(name)
	if !ok {
		return &document{}, errors.New("database not found")
	}
	return value.(*document), nil
}

type Action int

type GetPather interface {
	GetPath() []string
}

type CreateDatabaseCommand GetPather
type GetDatabaseCommand GetPather
type GetDocumentCommand GetPather
type PutDocumentCommand interface {
	getPath() []string
	getContents() []byte
	getUser() string
}

type SystemAccessor struct {
	s                       *System
	Status                  chan any
	DoCreateDatabaseCommand chan CreateDatabaseCommand
	DoGetDatabaseCommand    chan GetDatabaseCommand
	DoPutDocumentCommand    chan PutDocumentCommand
	DoGetDocumentCommand    chan GetDocumentCommand
}

func NewSystemAccessor(s *System) SystemAccessor {
	status := make(chan any)
	doCreateDatabaseCommand := make(chan CreateDatabaseCommand)
	doGetDatabaseCommand := make(chan GetDatabaseCommand)
	doPutDocumentCommand := make(chan PutDocumentCommand)
	doGetDocumentCommand := make(chan GetDocumentCommand)
	go func() {
		for {
			select {
			case command := <-doCreateDatabaseCommand:
				s.createDatabase(command.GetPath()[1])
				status <- nil

			case command := <-doGetDatabaseCommand:
				d, err := s.getDatabase(command.GetPath()[1])
				if err != nil {
					status <- "Database does not exist"
					return
				}
				docs := make([]document, 0)
				d.documents.Range(func(key any, value any) bool {
					v := value.(*document)
					docs = append(docs, document{v.getMeta(), v.getContents(), sync.Map{}})
					return true
				})
				status <- docs
			case command := <-doPutDocumentCommand:
				path := command.getPath()
				path = path[1:]
				dat, err := s.getDatabase(path[0])
				if err != nil {
					status <- "Database does not exist"
					return
				}
				path = path[1:]
				name := path[0]

				dat.addDocument(name, command.getContents(), command.getUser())
			case command := <-doGetDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				dat, err := s.getDatabase(path[0])
				if err != nil {
					status <- "Database does not exist"
					return
				}
				path = path[1:]
				doc, err := dat.getDocument(path[0])
				if err != nil {
					status <- "Document does not exist"
					return
				}
				status <- document{doc.getMeta(), doc.getContents(), sync.Map{}}
			}
		}
	}()

	return SystemAccessor{s, status, doCreateDatabaseCommand, doGetDatabaseCommand, doPutDocumentCommand, doGetDocumentCommand}
}
