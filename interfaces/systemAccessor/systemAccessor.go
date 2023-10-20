// An interface fo safe concurrent access of a system
package systemAccessor

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/document"
)

// utility types for commands

type PATCHoperations string

const (
	ArrayAdd    PATCHoperations = "ArrayAdd"
	ArrayRemove PATCHoperations = "ArrayRemove"
	ObjectAdd   PATCHoperations = "ObjectAdd"
)

type GetPather interface {
	GetPath() []string
}

type GetCollectionCommand interface {
	GetPather
	GetInterval() Interval
}

type PutDocumentCommand interface {
	GetPather
	GetContents() json.RawMessage
	GetUser() string
	GetTimestamp() int64
}
type PatchCommand interface {
	GetOp() PATCHoperations
	GetJsonPointer() string
	GetValue() json.RawMessage

}
type PatchDocumentCommand interface {
	GetPather
	GetPatchCommands() []PatchCommand
	GetUser() string
}
type SseContext interface {
	http.ResponseWriter
	http.Flusher
	context.Context
}

type Interval struct {
	L, R string
}

func (i Interval) GetInterval() Interval {
	return i
}

// a system accessor provides safe, concurrent access to the underlying data system
type SystemAccessor interface {
	CreateDatabaseCommand(path GetPather) (err error)
	CreateCollectionCommand(path GetPather) (err error)
	DeleteDatabaseCommand(path GetPather) (err error)
	DeleteCollectionCommand(path GetPather) (err error)
	GetDatabaseCommand(path GetPather, subscribe bool, stream SseContext, interval Interval) (docs []document.Document, err error)
	GetCollectionCommand(path GetPather, subscribe bool, stream SseContext, interval Interval) (docs []document.Document, err error)
	PutDocumentCommand(command PutDocumentCommand) (previouslyHere bool, err error)
	DeleteDocumentCommand(path GetPather) (err error)
	GetDocumentCommand(path GetPather, subscribe bool, stream SseContext) (doc document.Document, err error)
	PatchDocumentCommand(command PatchDocumentCommand) (attempted bool, err error)
	PostCollectionCommand(command PutDocumentCommand) (name string, err error)
	PostDatabaseCommand(command PutDocumentCommand) (name string, err error)
}
