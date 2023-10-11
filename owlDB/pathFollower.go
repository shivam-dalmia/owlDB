package owlDB

import (
	"fmt"

	subscribeabledocument "github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/subscribeable_document"
)

type pathFollowerVisitor[T any] interface {
	system(*System, []string) (T, error)
	database(*Database, []string) (T, error)
	document(*subscribeabledocument.SubscribableDocument, []string) (T, error)
	collection(*subscribeabledocument.Collection, []string) (T, error)
}

func acceptPathFollower[T any](value any, path []string, visitor pathFollowerVisitor[T]) (T, error) {

	switch val := value.(type) {
	case *System:
		return visitor.system(val, path)
	case *Database:
		return visitor.database(val, path)
	case *subscribeabledocument.SubscribableDocument:
		return visitor.document(val, path)
	case *subscribeabledocument.Collection:
		return visitor.collection(val, path)
	default:
		var zero T
		return zero, fmt.Errorf("invalid value: %v", value)
	}
}

type FollowPathToDocument struct{} /* implements owlDB.PathFollowerVisitor[document.Document]*/

func (f FollowPathToDocument) system(system *System, path []string) (*subscribeabledocument.SubscribableDocument, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("not found")
	}
	next, err := system.GetDatabase(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}

	return acceptPathFollower[*subscribeabledocument.SubscribableDocument](next, path[1:], f)
}

func (f FollowPathToDocument) database(database *Database, path []string) (*subscribeabledocument.SubscribableDocument, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("not found")
	}
	next, err := database.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}
	return acceptPathFollower[*subscribeabledocument.SubscribableDocument](next, path[1:], f)
}

func (f FollowPathToDocument) document(doc *subscribeabledocument.SubscribableDocument, path []string) (*subscribeabledocument.SubscribableDocument, error) {
	if len(path) == 0 {
		return doc, nil
	}
	next, err := doc.GetCollection(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}

	return acceptPathFollower[*subscribeabledocument.SubscribableDocument](next, path[1:], f)
}

func (f FollowPathToDocument) collection(collection *subscribeabledocument.Collection, path []string) (*subscribeabledocument.SubscribableDocument, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("not found")
	}
	next, err := collection.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}

	return acceptPathFollower[*subscribeabledocument.SubscribableDocument](next, path[1:], f)
}

func (s *System) FollowPathToDocument(path []string) (*subscribeabledocument.SubscribableDocument, error) {
	return acceptPathFollower[*subscribeabledocument.SubscribableDocument](s, path, FollowPathToDocument{})
}

type FollowPathToCollection struct{} /* implements owlDB.PathFollowerVisitor[document.Document]*/

func (f FollowPathToCollection) system(system *System, path []string) (*subscribeabledocument.Collection, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("not found")
	}
	next, err := system.GetDatabase(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}

	return acceptPathFollower[*subscribeabledocument.Collection](next, path[1:], f)
}

func (f FollowPathToCollection) database(database *Database, path []string) (*subscribeabledocument.Collection, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("not found")
	}
	next, err := database.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}
	return acceptPathFollower[*subscribeabledocument.Collection](next, path[1:], f)
}

func (f FollowPathToCollection) document(doc *subscribeabledocument.SubscribableDocument, path []string) (*subscribeabledocument.Collection, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("not found")
	}
	next, err := doc.GetCollection(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}

	return acceptPathFollower[*subscribeabledocument.Collection](next, path[1:], f)
}

func (f FollowPathToCollection) collection(collection *subscribeabledocument.Collection, path []string) (*subscribeabledocument.Collection, error) {
	if len(path) == 0 {
		return collection, nil
	}
	next, err := collection.GetDocument(path[0])

	if err != nil {
		return nil, fmt.Errorf("not found")
	}

	return acceptPathFollower[*subscribeabledocument.Collection](next, path[1:], f)
}

func (s *System) FollowPathToCollection(path []string) (*subscribeabledocument.Collection, error) {
	return acceptPathFollower[*subscribeabledocument.Collection](s, path, FollowPathToCollection{})
}
