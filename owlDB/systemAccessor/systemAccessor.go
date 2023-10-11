package systemAccessor

import (
	"encoding/json"
	"fmt"
	"strings"

	"log/slog"

	hashstring "github.com/RICE-COMP318-FALL23/owldb-p1group11/hashString"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB"
)

type UpdateDocumenter interface {
	UpdateDocument(path string, name string, contents []byte, user string, timestamp int64) (replaced bool, err error)
}
type DeleteDocumenter interface {
	DeleteDocument(path string) error
}

// a system accessor provides safe, concurrent access to the underlying data system
// this concrete implementation used channels to send and receive commands concurrently
type databaseSystemAccessor struct {
	system                    *owlDB.System
	databaseResponse          <-chan any
	errchan                   <-chan error
	subscribe                 chan<- ISystemAccessor.SseContext
	doCreateDatabaseCommand   chan<- ISystemAccessor.GetPather
	doDeleteDatabaseCommand   chan<- ISystemAccessor.GetPather
	doCreateCollectionCommand chan<- ISystemAccessor.GetPather
	doDeleteCollectionCommand chan<- ISystemAccessor.GetPather
	doGetDatabaseCommand      chan<- ISystemAccessor.GetCollectionCommand
	doGetCollectionCommand    chan<- ISystemAccessor.GetCollectionCommand
	doPutDocumentCommand      chan<- ISystemAccessor.PutDocumentCommand
	doGetDocumentCommand      chan<- ISystemAccessor.GetPather
	doDeleteDocumentCommand   chan<- ISystemAccessor.GetPather
	doPostCollectionCommand   chan<- ISystemAccessor.PutDocumentCommand
	doPostDatabaseCommand     chan<- ISystemAccessor.PutDocumentCommand
	doPatchDocumentCommand    chan<- ISystemAccessor.PatchDocumentCommand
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

func (s databaseSystemAccessor) DeleteDatabaseCommand(path ISystemAccessor.GetPather) (err error) {
	s.doDeleteDatabaseCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

func (s databaseSystemAccessor) CreateCollectionCommand(path ISystemAccessor.GetPather) (err error) {
	s.doCreateCollectionCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

func (s databaseSystemAccessor) DeleteCollectionCommand(path ISystemAccessor.GetPather) (err error) {
	s.doDeleteCollectionCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

type intervalGet struct {
	ISystemAccessor.GetPather
	interval ISystemAccessor.Interval
}

func (i intervalGet) GetInterval() ISystemAccessor.Interval {
	return i.interval
}

func (s databaseSystemAccessor) GetDatabaseCommand(path ISystemAccessor.GetPather, subscribe bool, stream ISystemAccessor.SseContext, interval ISystemAccessor.Interval) (docs []IDocument.IDocument, err error) {
	s.doGetDatabaseCommand <- intervalGet{path, interval}
	if subscribe {
		s.subscribe <- stream
	} else {
		s.subscribe <- nil
	}
	err, docs = (<-s.errchan), (<-s.databaseResponse).([]IDocument.IDocument)
	return
}

func (s databaseSystemAccessor) GetCollectionCommand(path ISystemAccessor.GetPather, subscribe bool, stream ISystemAccessor.SseContext, interval ISystemAccessor.Interval) (docs []IDocument.IDocument, err error) {
	s.doGetCollectionCommand <- intervalGet{path, interval}
	if subscribe {
		s.subscribe <- stream
	} else {
		s.subscribe <- nil
	}
	err, docs = (<-s.errchan), (<-s.databaseResponse).([]IDocument.IDocument)
	return
}

func (s databaseSystemAccessor) PutDocumentCommand(command ISystemAccessor.PutDocumentCommand) (replaced bool, err error) {
	s.doPutDocumentCommand <- command
	err, replaced = <-s.errchan, (<-s.databaseResponse).(bool)
	return
}

func (s databaseSystemAccessor) GetDocumentCommand(path ISystemAccessor.GetPather, subscribe bool, stream ISystemAccessor.SseContext) (doc IDocument.IDocument, err error) {
	s.doGetDocumentCommand <- path
	if subscribe {
		s.subscribe <- stream
	} else {
		s.subscribe <- nil
	}
	err, doc = <-s.errchan, (<-s.databaseResponse).(IDocument.IDocument)
	return
}

func (s databaseSystemAccessor) PatchDocumentCommand(command ISystemAccessor.PatchDocumentCommand) (attempted bool, err error) {
	s.doPatchDocumentCommand <- command
	err, attempted = <-s.errchan, (<-s.databaseResponse).(bool)
	return
}

func (s databaseSystemAccessor) DeleteDocumentCommand(path ISystemAccessor.GetPather) (err error) {
	s.doDeleteDocumentCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

func (s databaseSystemAccessor) PostCollectionCommand(command ISystemAccessor.PutDocumentCommand) (name string, err error) {
	s.doPostCollectionCommand <- command
	err, name = <-s.errchan, (<-s.databaseResponse).(string)
	return
}
func (s databaseSystemAccessor) PostDatabaseCommand(command ISystemAccessor.PutDocumentCommand) (name string, err error) {
	s.doPostDatabaseCommand <- command
	err, name = <-s.errchan, (<-s.databaseResponse).(string)
	return
}

// func (d databaseSystemAccessor) atomicPatch(command ISystemAccessor.PatchDocumentCommand, user string) (attempted bool, err error) {
// 	s := d.system
// 	path := command.GetPath()
// 	var doc IDocument.IDocument
// 	if doc, err = s.FollowPathToDocument(path[1:]); err != nil {
// 		attempted = false
// 		return
// 	}
// 	var udoc any
// 	if err = json.Unmarshal(doc.GetContents(), &udoc); err != nil {
// 		slog.Error("unable to unmarshal data", "error", err)
// 		attempted = false
// 		return
// 	}
// 	patches := command.GetPatchCommands()
// 	for _, patch := range patches {
// 		var patcher jsonPatchVisitor
// 		patcher, err = NewJsonPatcher(patch)
// 		if err != nil {
// 			attempted = true
// 			return
// 		}
// 		udoc, err = patcher.Patch(udoc)
// 		if err != nil {
// 			attempted = true
// 			return
// 		}
// 	}
// 	newContents, err := json.Marshal(udoc)
// 	if err != nil {
// 		attempted = true
// 		return
// 	}
// 	doc.SetContents(newContents, user)
// 	err = nil
// 	attempted = true
// 	return
// }

// This function builds the collection of channels, and also spawns a
// handler goroutine that services requests on those channels
func NewDatabaseSystemAccessor(s *owlDB.System) databaseSystemAccessor {
	// Make channels that are all unbuffered, we rely on the blocking to synchronize commands and responses
	status := make(chan any)
	errchan := make(chan error)
	subscribe := make(chan ISystemAccessor.SseContext)
	doCreateDatabaseCommand := make(chan ISystemAccessor.GetPather)
	doCreateCollectionCommand := make(chan ISystemAccessor.GetPather)
	doDeleteDatabaseCommand := make(chan ISystemAccessor.GetPather)
	doDeleteDocumentCommand := make(chan ISystemAccessor.GetPather)
	doDeleteCollectionCommand := make(chan ISystemAccessor.GetPather)
	doGetDatabaseCommand := make(chan ISystemAccessor.GetCollectionCommand)
	doGetCollectionCommand := make(chan ISystemAccessor.GetCollectionCommand)
	doPutDocumentCommand := make(chan ISystemAccessor.PutDocumentCommand)
	doGetDocumentCommand := make(chan ISystemAccessor.GetPather)
	doPostDatabaseCommand := make(chan ISystemAccessor.PutDocumentCommand)
	doPostCollectionCommand := make(chan ISystemAccessor.PutDocumentCommand)
	doPatchDocumentCommand := make(chan ISystemAccessor.PatchDocumentCommand)

	// Spawn the servicer
	go func() {
		// Go forever
	currentCommand:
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
			case command := <-doDeleteDatabaseCommand:
				err := s.DeleteDatabase(command.GetPath()[1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil
			case command := <-doCreateCollectionCommand:
				path := command.GetPath()
				doc, err := s.FollowPathToDocument(path[1 : len(path)-1])
				if err != nil {
					errchan <- err
					status <- nil
					continue currentCommand
				}
				_, err = doc.CreateCollection(path[len(path)-1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil
			case command := <-doDeleteCollectionCommand:
				path := command.GetPath()
				doc, err := s.FollowPathToDocument(path[1 : len(path)-1])
				if err != nil {
					errchan <- err
					status <- nil
					continue currentCommand
				}
				err = doc.DeleteCollection(path[len(path)-1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil
			case command := <-doDeleteDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				var col DeleteDocumenter
				var err error
				if len(path) == 2 {
					col, err = s.GetDatabase(path[0])
				} else {
					col, err = s.FollowPathToCollection(path[:len(path)-1])
				}
				if err != nil {
					errchan <- err
					status <- false
					continue currentCommand
				}
				err = col.DeleteDocument(path[len(path)-1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil

			case command := <-doGetDatabaseCommand:
				subscriber := <-subscribe
				d, err := s.GetDatabase(command.GetPath()[1])
				docs := make([]IDocument.IDocument, 0)

				if err != nil {
					errchan <- err
					status <- docs
					continue currentCommand
				}
				if subscriber != nil {
					d.Subscribe(subscriber, command.GetInterval())
					d.SendUpdateStatus()
				}
				docs, err = d.GetAllDocumentsInInterval(command.GetInterval())
				if err != nil {
					errchan <- err
					status <- docs
					continue currentCommand
				}
				errchan <- nil
				status <- docs
			case command := <-doGetCollectionCommand:
				subscriber := <-subscribe
				path := command.GetPath()
				c, err := s.FollowPathToCollection(path[1:])
				docs := make([]IDocument.IDocument, 0)
				if err != nil {
					errchan <- err
					status <- docs
					continue currentCommand
				}
				if subscriber != nil {
					c.Subscribe(subscriber, command.GetInterval())
					c.SendUpdateStatus()
				}
				docs, err = c.GetAllDocumentsInInterval(command.GetInterval())
				if err != nil {
					errchan <- err
					status <- docs
					continue currentCommand
				}
				errchan <- nil
				status <- docs
			case command := <-doPutDocumentCommand:
				path := command.GetPath()
				path = path[1:]
				var col UpdateDocumenter
				var err error
				if len(path) == 2 {
					col, err = s.GetDatabase(path[0])
				} else {
					col, err = s.FollowPathToCollection(path[:len(path)-1])
				}
				if err != nil {
					errchan <- err
					status <- false
					continue currentCommand
				}
				path = path[1:]
				name := path[len(path)-1]

				replaced, err := col.UpdateDocument(strings.Join(command.GetPath()[2:], "/"), name, command.GetContents(), command.GetUser(), command.GetTimestamp())
				errchan <- err
				status <- replaced
			case command := <-doPostDatabaseCommand:
				path := command.GetPath()
				path = path[1:]
				dat, err := s.GetDatabase(path[0])
				if err != nil {
					errchan <- err
					status <- false
					continue currentCommand
				}
				name := hashstring.HashStringToName(strings.Join(command.GetPath(), "") + fmt.Sprintf("%d", dat.NumDocs()))

				dat.UpdateDocument(strings.Join(command.GetPath()[2:], "/")+name, name, command.GetContents(), command.GetUser(), 0)
				errchan <- nil
				status <- name
			case command := <-doPostCollectionCommand:
				path := command.GetPath()
				path = path[1:]
				col, err := s.FollowPathToCollection(path)
				if err != nil {
					errchan <- err
					status <- false
					continue currentCommand
				}
				name := hashstring.HashStringToName(strings.Join(command.GetPath(), "") + fmt.Sprintf("%d", col.NumDocs()))

				col.UpdateDocument(strings.Join(command.GetPath()[2:], "/")+name, name, command.GetContents(), command.GetUser(), 0)
				errchan <- nil
				status <- name
			case command := <-doGetDocumentCommand:
				subscriber := <-subscribe
				path := command.GetPath()
				doc, err := s.FollowPathToDocument(path[1:])
				if err != nil {
					errchan <- err
					status <- s.EmptyDoc()
					continue currentCommand
				}
				if subscriber != nil {
					doc.Subscribe(subscriber)
					doc.SendUpdateStatus()
				}
				errchan <- nil
				status <- doc
			case command := <-doPatchDocumentCommand:
				path := command.GetPath()
				var doc IDocument.IDocument
				var err error
				if doc, err = s.FollowPathToDocument(path[1:]); err != nil {
					errchan <- err
					status <- false
					continue currentCommand
				}
				var udoc any
				if err = json.Unmarshal(doc.GetContents(), &udoc); err != nil {
					slog.Error("unable to unmarshal data", "error", err)
					errchan <- err
					status <- false
					continue currentCommand
				}
				patches := command.GetPatchCommands()
				for _, patch := range patches {
					var patcher jsonPatchVisitor
					patcher, err = NewJsonPatcher(patch)
					if err != nil {
						errchan <- err
						status <- true
						continue currentCommand
					}
					udoc, err = patcher.Patch(udoc)
					if err != nil {
						errchan <- err
						status <- true
						continue currentCommand
					}
				}
				newContents, err := json.Marshal(udoc)
				if err != nil {
					errchan <- err
					status <- true
					continue currentCommand
				}
				doc.SetContents(newContents, command.GetUser())
				errchan <- nil
				status <- true

			}
		}
	}()
	// return the struct for users to interact with
	return databaseSystemAccessor{system: s, subscribe: subscribe, databaseResponse: status, errchan: errchan, doCreateDatabaseCommand: doCreateDatabaseCommand, doGetDatabaseCommand: doGetDatabaseCommand, doPutDocumentCommand: doPutDocumentCommand, doGetDocumentCommand: doGetDocumentCommand, doCreateCollectionCommand: doCreateCollectionCommand, doGetCollectionCommand: doGetCollectionCommand, doDeleteDatabaseCommand: doDeleteDatabaseCommand, doDeleteCollectionCommand: doDeleteCollectionCommand, doDeleteDocumentCommand: doDeleteDocumentCommand, doPostCollectionCommand: doPostCollectionCommand, doPostDatabaseCommand: doPostDatabaseCommand, doPatchDocumentCommand: doPatchDocumentCommand}
}
