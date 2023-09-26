package ISystemAccessor

import (
	"encoding/json"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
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
type CreateDatabaseCommand GetPather
type GetDatabaseCommand GetPather
type GetDocumentCommand GetPather
type PutDocumentCommand interface {
	GetPather
	GetContents() json.RawMessage
	GetUser() string
}
type PatchCommand interface {
	GetOp() PATCHoperations
	GetJsonPointer() string
	GetValue() json.RawMessage
}
type PatchDocumentCommand interface {
	GetPather
	GetPatchCommands() []PatchCommand
}

// a system accessor provides safe, concurrent access to the underlying data system
type SystemAccessor interface {
	CreateDatabaseCommand(path GetPather) (err error)
	GetDatabaseCommand(path GetPather) (docs []IDocument.IDocument, err error)
	PutDocumentCommand(command PutDocumentCommand) (doc bool, err error)
	GetDocumentCommand(path GetPather) (doc IDocument.IDocument, err error)
	PatchDocumentCommand(command PatchDocumentCommand) (attempted bool, err error)
}
