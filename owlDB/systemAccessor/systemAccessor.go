package systemAccessor

import (
	"errors"
	"strings"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB"
)

// a system accessor provides safe, concurrent access to the underlying data system
// this concrete implementation used channels to send and receive commands concurrently
type databaseSystemAccessor struct {
	databaseResponse        <-chan any
	errchan                 <-chan error
	doCreateDatabaseCommand chan<- ISystemAccessor.CreateDatabaseCommand
	doGetDatabaseCommand    chan<- ISystemAccessor.GetDatabaseCommand
	doPutDocumentCommand    chan<- ISystemAccessor.PutDocumentCommand
	doGetDocumentCommand    chan<- ISystemAccessor.GetDocumentCommand
}

// Since all channels are unbuffered and  we block on sending,
// we know when we receive a response it will be ours, since
// the servicer goroutine only handles one request at a time

// These methods abstract away the channel implementation and strongly type the
// response (the response channel is typed as any simply because it would get unwieldy)
// to make a response channel for every type, and would be functionally the same as
// asserting the any). These methods contain the any in this package only, so we will
// be okay.
func (s databaseSystemAccessor) CreateDatabaseCommand(path ISystemAccessor.GetPather) (err error) {
	s.doCreateDatabaseCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

func (s databaseSystemAccessor) GetDatabaseCommand(path ISystemAccessor.GetPather) (docs []IDocument.IDocument, err error) {
	s.doGetDatabaseCommand <- path
	err, docs = (<-s.errchan), (<-s.databaseResponse).([]IDocument.IDocument)
	return
}

func (s databaseSystemAccessor) PutDocumentCommand(command ISystemAccessor.PutDocumentCommand) (doc bool, err error) {
	s.doPutDocumentCommand <- command
	err, doc = <-s.errchan, (<-s.databaseResponse).(bool)
	return
}

func (s databaseSystemAccessor) GetDocumentCommand(path ISystemAccessor.GetPather) (doc IDocument.IDocument, err error) {
	s.doGetDocumentCommand <- path
	err, doc = <-s.errchan, (<-s.databaseResponse).(IDocument.IDocument)
	return
}

// This function builds the collection of channels, and also spawns a
// handler goroutine that services requests on those channels
func NewDatabaseSystemAccessor(s *owlDB.System) databaseSystemAccessor {
	// Make channels that are all unbuffered, we rely on the blocking to synchronize commands and responses
	status := make(chan any)
	errchan := make(chan error)
	doCreateDatabaseCommand := make(chan ISystemAccessor.CreateDatabaseCommand)
	doGetDatabaseCommand := make(chan ISystemAccessor.GetDatabaseCommand)
	doPutDocumentCommand := make(chan ISystemAccessor.PutDocumentCommand)
	doGetDocumentCommand := make(chan ISystemAccessor.GetDocumentCommand)

	// Spawn the servicer
	go func() {
		// Go forever
		for {
			// if there is an incoming command, service it and send the responses
			select {
			case command := <-doCreateDatabaseCommand:
				err := s.CreateDatabase(command.GetPath()[1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil

			case command := <-doGetDatabaseCommand:
				d, err := s.GetDatabase(command.GetPath()[1])
				docs := make([]IDocument.IDocument, 0)

				if err != nil {
					errchan <- err
					status <- docs
					continue
				}
				docs, err = d.GetAllDocuments()
				if err != nil {
					errchan <- err
					status <- docs
					continue
				}
				errchan <- nil
				status <- docs
			case command := <-doPutDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				dat, err := s.GetDatabase(path[0])
				if err != nil {
					errchan <- err
					status <- false
					continue
				}
				path = path[1:]
				name := path[0]

				replaced, err := dat.AddDocument(strings.Join(command.GetPath()[2:], "/"), name, command.GetContents(), command.GetUser())
				errchan <- err
				status <- replaced
			case command := <-doGetDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				dat, err := s.GetDatabase(path[0])
				if err != nil {
					errchan <- errors.New("database does not exist")
					status <- s.EmptyDoc()
					continue
				}
				path = path[1:]
				doc, err := dat.GetDocument(path[0])
				if err != nil {
					errchan <- errors.New("document does not exist")
					status <- doc
					continue
				}
				errchan <- nil
				status <- doc
			}
		}
	}()

	// return the struct for users to interact with
	return databaseSystemAccessor{databaseResponse: status, errchan: errchan, doCreateDatabaseCommand: doCreateDatabaseCommand, doGetDatabaseCommand: doGetDatabaseCommand, doPutDocumentCommand: doPutDocumentCommand, doGetDocumentCommand: doGetDocumentCommand}
}
