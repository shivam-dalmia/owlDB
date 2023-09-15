package systemAccessor

import (
	"encoding/json"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/document"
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

type SystemAccessor interface {
	CreateDatabaseCommand(path GetPather) (err error)
	GetDatabaseCommand(path GetPather) (docs []document.Idocument, err error)
	PutDocumentCommand(command PutDocumentCommand) (doc bool, err error)
	GetDocumentCommand(path GetPather) (doc document.Idocument, err error)
}
