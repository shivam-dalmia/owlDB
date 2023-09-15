package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	Idocument "github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/systemAccessor"
)

type System struct {
	databases sync.Map /*[string]*database*/
}

func (s *System) createDatabase(name string) error {
	if _, ok := s.databases.Load(name); ok {
		return fmt.Errorf("unable to create database, %s already exists", name)
	}
	s.databases.Store(name, &database{})
	return nil
}

func (s *System) getDatabase(name string) (*database, error) {
	value, ok := s.databases.Load(name)
	if !ok {
		return &database{}, errors.New("database does not exist")
	}
	return value.(*database), nil
}

type database struct {
	documents sync.Map /*[string]*document*/
}

func newDocument(path string, contents json.RawMessage, user string) document {
	return document{metadata: Idocument.Metadata{
		CreatedBy:      user,
		CreatedAt:      time.Now().UnixMilli(),
		LastModifiedBy: user,
		LastModifiedAt: time.Now().UnixMilli(),
	},
		contents:     contents,
		relativePath: path,
	}
}

func (d *database) addDocument(path string, name string, contents json.RawMessage, user string) (replaced bool) {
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

type document struct {
	relativePath string
	metadata     Idocument.Metadata
	contents     json.RawMessage
	collections  sync.Map /*[string]*collection*/
}

func (d *document) setContents(contents json.RawMessage, user string) {
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()
	d.contents = contents
}

func (d document) GetRelativePath() string {
	return d.relativePath
}
func (d document) GetContents() json.RawMessage {
	return d.contents
}
func (d document) GetMeta() Idocument.Metadata {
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

func (c *collection) addDocument(path string, name string, contents json.RawMessage, user string) {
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

type databaseSystemAccessor struct {
	databaseResponse        chan any
	errchan                 chan error
	doCreateDatabaseCommand chan systemAccessor.CreateDatabaseCommand
	doGetDatabaseCommand    chan systemAccessor.GetDatabaseCommand
	doPutDocumentCommand    chan systemAccessor.PutDocumentCommand
	doGetDocumentCommand    chan systemAccessor.GetDocumentCommand
}

func (s databaseSystemAccessor) CreateDatabaseCommand(path systemAccessor.GetPather) (err error) {
	s.doCreateDatabaseCommand <- path
	err, _ = <-s.errchan, <-s.databaseResponse
	return
}

func (s databaseSystemAccessor) GetDatabaseCommand(path systemAccessor.GetPather) (docs []Idocument.Idocument, err error) {
	s.doGetDatabaseCommand <- path
	err, docs = (<-s.errchan), (<-s.databaseResponse).([]Idocument.Idocument)
	return
}

func (s databaseSystemAccessor) PutDocumentCommand(command systemAccessor.PutDocumentCommand) (doc bool, err error) {
	s.doPutDocumentCommand <- command
	err, doc = <-s.errchan, (<-s.databaseResponse).(bool)
	return
}

func (s databaseSystemAccessor) GetDocumentCommand(path systemAccessor.GetPather) (doc Idocument.Idocument, err error) {
	s.doGetDocumentCommand <- path
	err, doc = <-s.errchan, (<-s.databaseResponse).(Idocument.Idocument)
	return
}

func NewDatabaseSystemAccessor(s *System) databaseSystemAccessor {
	status := make(chan any)
	errchan := make(chan error)
	doCreateDatabaseCommand := make(chan systemAccessor.CreateDatabaseCommand)
	doGetDatabaseCommand := make(chan systemAccessor.GetDatabaseCommand)
	doPutDocumentCommand := make(chan systemAccessor.PutDocumentCommand)
	doGetDocumentCommand := make(chan systemAccessor.GetDocumentCommand)
	go func() {
		for {
			select {
			case command := <-doCreateDatabaseCommand:
				err := s.createDatabase(command.GetPath()[1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil

			case command := <-doGetDatabaseCommand:
				d, err := s.getDatabase(command.GetPath()[1])
				docs := make([]Idocument.Idocument, 0)

				if err != nil {
					errchan <- err
					status <- docs
					continue
				}
				d.documents.Range(func(key any, value any) bool {
					v := value.(*document)
					docs = append(docs, &document{v.GetRelativePath(), v.GetMeta(), v.GetContents(), sync.Map{}})
					return true
				})
				errchan <- nil
				status <- docs
			case command := <-doPutDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				dat, err := s.getDatabase(path[0])
				if err != nil {
					errchan <- err
					status <- false
					continue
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
					continue
				}
				path = path[1:]
				doc, err := dat.getDocument(path[0])
				if err != nil {
					errchan <- errors.New("document does not exist")
					status <- document{}
					continue
				}
				errchan <- nil
				status <- &document{doc.GetRelativePath(), doc.GetMeta(), doc.GetContents(), sync.Map{}}
			}
		}
	}()

	return databaseSystemAccessor{databaseResponse: status, errchan: errchan, doCreateDatabaseCommand: doCreateDatabaseCommand, doGetDatabaseCommand: doGetDatabaseCommand, doPutDocumentCommand: doPutDocumentCommand, doGetDocumentCommand: doGetDocumentCommand}
}
