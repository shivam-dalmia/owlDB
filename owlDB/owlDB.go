package owlDB

import (
	"errors"
	"fmt"
	"sync"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/document"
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

type PathFollowerVisitor[T any] interface {
	System(*System, []string) (T, error)
	Database(*Database, []string) (T, error)
	Document(*document.Document, []string) (T, error)
	Collection(*document.Collection, []string) (T, error)
}

func AcceptPathFollower[T any](value any, path []string, visitor PathFollowerVisitor[T]) (T, error) {

	switch val := value.(type) {
	case *System:
		return visitor.System(val, path)
	case *Database:
		return visitor.Database(val, path)
	case *document.Document:
		return visitor.Document(val, path)
	case *document.Collection:
		return visitor.Collection(val, path)
	default:
		var zero T
		return zero, fmt.Errorf("invalid value: %v", value)
	}
}

type FollowPathToDocument struct{} /* implements owlDB.PathFollowerVisitor[document.Document]*/

func (f FollowPathToDocument) System(system *System, path []string) (IDocument.IDocument, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("database does not exist")
	}
	next, err := system.GetDatabase(path[0])

	if err != nil {
		return nil, fmt.Errorf("database does not exist")
	}

	return AcceptPathFollower[IDocument.IDocument](next, path[1:], f)
}

func (f FollowPathToDocument) Database(database *Database, path []string) (IDocument.IDocument, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("document does not exist")
	}
	next, err := database.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("document does not exist")
	}
	return AcceptPathFollower[IDocument.IDocument](next, path[1:], f)
}

func (f FollowPathToDocument) Document(doc *document.Document, path []string) (IDocument.IDocument, error) {
	if len(path) == 0 {
		return doc, nil
	}
	next, err := doc.GetCollection(path[0])

	if err != nil {
		return nil, fmt.Errorf("didnt find %s", path[0])
	}

	return AcceptPathFollower[IDocument.IDocument](next, path[1:], f)
}

func (f FollowPathToDocument) Collection(collection *document.Collection, path []string) (IDocument.IDocument, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("document does not exist")
	}
	next, err := collection.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("document does not exist")
	}

	return AcceptPathFollower[IDocument.IDocument](next, path[1:], f)
}

func (s *System) FollowPathToDocument(path []string) (IDocument.IDocument, error) {
	return AcceptPathFollower[IDocument.IDocument](s, path, FollowPathToDocument{})
}
