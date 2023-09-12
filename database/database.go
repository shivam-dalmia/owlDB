package database

import (
	"errors"
	"strings"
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

func newDocument(path string, contents []byte, user string) document {
	return document{metadata: Metadata{
		CreatedBy:      user,
		CreatedAt:      time.Now().UnixMilli(),
		LastModifiedBy: user,
		LastModifiedAt: time.Now().UnixMilli(),
	},
		contents:     contents,
		relativePath: path,
	}
}

func (d *database) addDocument(path string, name string, contents []byte, user string) (replaced bool) {
	doc := newDocument(path, contents, user)
	replaced = false
	if _, ok := d.documents.Load(name); ok {
		replaced = true
	}
	d.documents.Store(name, &doc)
	return
}

func (d *database) getDocument(name string) (*document, error) {
	value, ok := d.documents.Load(name)
	if !ok {
		return &document{}, errors.New("database not found")
	}
	return value.(*document), nil
}

type Metadata struct {
	CreatedBy      string `json:"createdBy"`
	CreatedAt      int64  `json:"createdAt"`
	LastModifiedBy string `json:"lastModifiedBy"`
	LastModifiedAt int64  `json:"lastModifiedAt"`
}

type Idocument interface {
	GetRelativePath() string
	GetContents() []byte
	GetMeta() Metadata
}
type document struct {
	relativePath string
	metadata     Metadata
	contents     []byte
	collections  sync.Map /*[string]*collection*/
}

func (d *document) setContents(contents []byte, user string) {
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()
	d.contents = contents
}

func (d *document) GetRelativePath() string {
	return d.relativePath
}
func (d *document) GetContents() []byte {
	return d.contents
}
func (d *document) GetMeta() Metadata {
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

func (c *collection) addDocument(path string, name string, contents []byte, user string) {
	doc := newDocument(path, contents, user)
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
	GetPath() []string
	GetContents() []byte
	GetUser() string
}

type SystemAccessor struct {
	s                       *System
	Status                  chan any
	Errchan                 chan error
	DoCreateDatabaseCommand chan CreateDatabaseCommand
	DoGetDatabaseCommand    chan GetDatabaseCommand
	DoPutDocumentCommand    chan PutDocumentCommand
	DoGetDocumentCommand    chan GetDocumentCommand
}

func NewSystemAccessor(s *System) SystemAccessor {
	status := make(chan any)
	errchan := make(chan error)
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
				docs := make([]Idocument, 0)
				d.documents.Range(func(key any, value any) bool {
					v := value.(*document)
					docs = append(docs, &document{v.GetRelativePath(), v.GetMeta(), v.GetContents(), sync.Map{}})
					return true
				})
				status <- docs
			case command := <-doPutDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				dat, err := s.getDatabase(path[0])
				if err != nil {
					errchan <- errors.New("database does not exist")
					status <- false
					return
				}
				path = path[1:]
				name := path[0]

				replaced := dat.addDocument(strings.Join(command.GetPath()[2:], "/"), name, command.GetContents(), command.GetUser())
				errchan <- nil
				status <- replaced
			case command := <-doGetDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				dat, err := s.getDatabase(path[0])
				if err != nil {
					errchan <- errors.New("database does not exist")
					status <- document{}
					return
				}
				path = path[1:]
				doc, err := dat.getDocument(path[0])
				if err != nil {
					errchan <- errors.New("document does not exist")
					status <- document{}
					return
				}
				errchan <- nil
				status <- &document{doc.GetRelativePath(), doc.GetMeta(), doc.GetContents(), sync.Map{}}
			}
		}
	}()

	return SystemAccessor{s, status, errchan, doCreateDatabaseCommand, doGetDatabaseCommand, doPutDocumentCommand, doGetDocumentCommand}
}
