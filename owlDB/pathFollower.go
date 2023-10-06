package owlDB

import (
	"fmt"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/document"
)

type pathFollowerVisitor[T any] interface {
	system(*System, []string) (T, error)
	database(*Database, []string) (T, error)
	document(*document.Document, []string) (T, error)
	collection(*document.Collection, []string) (T, error)
}

func acceptPathFollower[T any](value any, path []string, visitor pathFollowerVisitor[T]) (T, error) {

	switch val := value.(type) {
	case *System:
		return visitor.system(val, path)
	case *Database:
		return visitor.database(val, path)
	case *document.Document:
		return visitor.document(val, path)
	case *document.Collection:
		return visitor.collection(val, path)
	default:
		var zero T
		return zero, fmt.Errorf("invalid value: %v", value)
	}
}

type FollowPathToDocument struct{} /* implements owlDB.PathFollowerVisitor[document.Document]*/

func (f FollowPathToDocument) system(system *System, path []string) (*document.Document, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("database does not exist")
	}
	next, err := system.GetDatabase(path[0])

	if err != nil {
		return nil, fmt.Errorf("database does not exist")
	}

	return acceptPathFollower[*document.Document](next, path[1:], f)
}

func (f FollowPathToDocument) database(database *Database, path []string) (*document.Document, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("document does not exist")
	}
	next, err := database.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("document does not exist")
	}
	return acceptPathFollower[*document.Document](next, path[1:], f)
}

func (f FollowPathToDocument) document(doc *document.Document, path []string) (*document.Document, error) {
	if len(path) == 0 {
		return doc, nil
	}
	next, err := doc.GetCollection(path[0])

	if err != nil {
		return nil, fmt.Errorf("didnt find %s", path[0])
	}

	return acceptPathFollower[*document.Document](next, path[1:], f)
}

func (f FollowPathToDocument) collection(collection *document.Collection, path []string) (*document.Document, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("document does not exist")
	}
	next, err := collection.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("document does not exist")
	}

	return acceptPathFollower[*document.Document](next, path[1:], f)
}

func (s *System) FollowPathToDocument(path []string) (*document.Document, error) {
	return acceptPathFollower[*document.Document](s, path, FollowPathToDocument{})
}

type FollowPathToCollection struct{} /* implements owlDB.PathFollowerVisitor[document.Document]*/

func (f FollowPathToCollection) system(system *System, path []string) (*document.Collection, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("database does not exist")
	}
	next, err := system.GetDatabase(path[0])

	if err != nil {
		return nil, fmt.Errorf("database does not exist")
	}

	return acceptPathFollower[*document.Collection](next, path[1:], f)
}

func (f FollowPathToCollection) database(database *Database, path []string) (*document.Collection, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("document does not exist")
	}
	next, err := database.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("document does not exist")
	}
	return acceptPathFollower[*document.Collection](next, path[1:], f)
}

func (f FollowPathToCollection) document(doc *document.Document, path []string) (*document.Collection, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("collection does not exist")
	}
	next, err := doc.GetCollection(path[0])

	if err != nil {
		return nil, fmt.Errorf("collection does not exist")
	}

	return acceptPathFollower[*document.Collection](next, path[1:], f)
}

func (f FollowPathToCollection) collection(collection *document.Collection, path []string) (*document.Collection, error) {
	if len(path) == 0 {
		return collection, nil
	}
	next, err := collection.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("document does not exist")
	}

	return acceptPathFollower[*document.Collection](next, path[1:], f)
}

func (s *System) FollowPathToCollection(path []string) (*document.Collection, error) {
	return acceptPathFollower[*document.Collection](s, path, FollowPathToCollection{})
}
