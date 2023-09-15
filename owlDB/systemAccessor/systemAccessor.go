package systemAccessor

import (
	"errors"
	"strings"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB"
)

type databaseSystemAccessor struct {
	databaseResponse        chan any
	errchan                 chan error
	doCreateDatabaseCommand chan ISystemAccessor.CreateDatabaseCommand
	doGetDatabaseCommand    chan ISystemAccessor.GetDatabaseCommand
	doPutDocumentCommand    chan ISystemAccessor.PutDocumentCommand
	doGetDocumentCommand    chan ISystemAccessor.GetDocumentCommand
}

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

func NewDatabaseSystemAccessor(s *owlDB.System) databaseSystemAccessor {
	status := make(chan any)
	errchan := make(chan error)
	doCreateDatabaseCommand := make(chan ISystemAccessor.CreateDatabaseCommand)
	doGetDatabaseCommand := make(chan ISystemAccessor.GetDatabaseCommand)
	doPutDocumentCommand := make(chan ISystemAccessor.PutDocumentCommand)
	doGetDocumentCommand := make(chan ISystemAccessor.GetDocumentCommand)
	go func() {
		for {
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

				replaced := dat.AddDocument(strings.Join(command.GetPath()[2:], "/"), name, command.GetContents(), command.GetUser())
				errchan <- nil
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

	return databaseSystemAccessor{databaseResponse: status, errchan: errchan, doCreateDatabaseCommand: doCreateDatabaseCommand, doGetDatabaseCommand: doGetDatabaseCommand, doPutDocumentCommand: doPutDocumentCommand, doGetDocumentCommand: doGetDocumentCommand}
}
