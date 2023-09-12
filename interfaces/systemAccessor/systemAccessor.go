package systemAccessor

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
	Status                  chan any
	Errchan                 chan error
	DoCreateDatabaseCommand chan CreateDatabaseCommand
	DoGetDatabaseCommand    chan GetDatabaseCommand
	DoPutDocumentCommand    chan PutDocumentCommand
	DoGetDocumentCommand    chan GetDocumentCommand
}
