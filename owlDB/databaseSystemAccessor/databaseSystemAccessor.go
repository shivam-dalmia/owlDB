// This package provides a concrete implementation of a concurrent interface
// to interact with the stored data in the database.
// It also defines a scheme for PATCHing documents that makes use of a visitor pattern
package databaseSystemAccessor

import (
	"encoding/json"
	"fmt"
	"strings"

	"log/slog"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/systemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB"
)

// An interface for something that can update (add/replace) a document (collection or database in this case)
type UpdateDocumenter interface {
	UpdateDocument(path string, name string, contents []byte, user string, timestamp int64) (previouslyHere bool, err error)
}

// An interface for something that can delete a document (collection or database in this case)
type DeleteDocumenter interface {
	DeleteDocument(path string) error
}

// a system accessor must provide safe, concurrent access to the underlying data system
// this concrete implementation uses channels to send and receive commands concurrently.
//
// Since all channels are unbuffered and  we block on sending,
// we know when we receive a response on databaseResponse or errchan a it will be ours,
// since the servicer goroutine only handles one request at a time and all other requests
// will be waiting to even send something over their command channel
type databaseSystemAccessor struct {
	databaseResponse          <-chan any                                 // A generic channel for responses, typed as any for flexibility
	errchan                   <-chan error                               // err response channel
	subscribe                 chan<- systemAccessor.SseContext           // Command channel
	doCreateDatabaseCommand   chan<- systemAccessor.GetPather            // ^
	doDeleteDatabaseCommand   chan<- systemAccessor.GetPather            // ^
	doCreateCollectionCommand chan<- systemAccessor.GetPather            // ^
	doDeleteCollectionCommand chan<- systemAccessor.GetPather            // ^
	doGetDatabaseCommand      chan<- systemAccessor.GetCollectionCommand // ^
	doGetCollectionCommand    chan<- systemAccessor.GetCollectionCommand // ^
	doPutDocumentCommand      chan<- systemAccessor.PutDocumentCommand   // ^
	doGetDocumentCommand      chan<- systemAccessor.GetPather            // ^
	doDeleteDocumentCommand   chan<- systemAccessor.GetPather            // ^
	doPostCollectionCommand   chan<- systemAccessor.PutDocumentCommand   // ^
	doPostDatabaseCommand     chan<- systemAccessor.PutDocumentCommand   // ^
	doPatchDocumentCommand    chan<- systemAccessor.PatchDocumentCommand // ^
}

// The following methods satisfy the systemAccessor interface, abstract away
// the channel implementation of databaseSystemAccessor, and strongly type the response
// (the response channel is typed as any simply because it would get unwieldy
// to make a response channel for every type, and would be functionally the same as
// asserting the any). These methods contain the any in this package only, so we will
// be okay.

// Create a database (used by GET on a database)
func (s databaseSystemAccessor) CreateDatabaseCommand(path systemAccessor.GetPather) (err error) {
	s.doCreateDatabaseCommand <- path // <- Block here until our command is read
	err = <-s.errchan                 // <- at this point we know our command is the one getting processed
	<-s.databaseResponse              //    so anything on these two channels is ours
	return
}

// Delete a database (used by DELETE on a database)
func (s databaseSystemAccessor) DeleteDatabaseCommand(path systemAccessor.GetPather) (err error) {
	s.doDeleteDatabaseCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

// Create a database (used by GET on a collection)
func (s databaseSystemAccessor) CreateCollectionCommand(path systemAccessor.GetPather) (err error) {
	s.doCreateCollectionCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

// Delete a database (used by DELETE on a database)
func (s databaseSystemAccessor) DeleteCollectionCommand(path systemAccessor.GetPather) (err error) {
	s.doDeleteCollectionCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

// Get all documents in a database, subject to subscribe and interval parameters (used by database GET)
func (s databaseSystemAccessor) GetDatabaseCommand(path systemAccessor.GetPather, subscribe bool, stream systemAccessor.SseContext, interval systemAccessor.Interval) (docs []document.Document, err error) {
	s.doGetDatabaseCommand <- struct { // <- Block here until our command is read
		systemAccessor.GetPather
		systemAccessor.Interval
	}{path, interval}
	// <- at this point we know our command is the one getting processed
	//    so anything received or sent is ours
	if subscribe {
		s.subscribe <- stream
	} else {
		s.subscribe <- nil
	}
	err, docs = (<-s.errchan), (<-s.databaseResponse).([]document.Document)
	return
}

// Get all documents in a collection, subject to subscribe and interval parameters (used by collection GET)
func (s databaseSystemAccessor) GetCollectionCommand(path systemAccessor.GetPather, subscribe bool, stream systemAccessor.SseContext, interval systemAccessor.Interval) (docs []document.Document, err error) {
	s.doGetCollectionCommand <- struct {
		systemAccessor.GetPather
		systemAccessor.Interval
	}{path, interval}
	if subscribe {
		s.subscribe <- stream
	} else {
		s.subscribe <- nil
	}
	err, docs = (<-s.errchan), (<-s.databaseResponse).([]document.Document)
	return
}

// Create or replace a document at that path (conditionally if a timestamp is given) (used by document PUT)
func (s databaseSystemAccessor) PutDocumentCommand(command systemAccessor.PutDocumentCommand) (previouslyHere bool, err error) {
	s.doPutDocumentCommand <- command
	err, previouslyHere = <-s.errchan, (<-s.databaseResponse).(bool)
	return
}

// Get the document at this path, subject to subscribe parameters (used by document GET)
func (s databaseSystemAccessor) GetDocumentCommand(path systemAccessor.GetPather, subscribe bool, stream systemAccessor.SseContext) (doc document.Document, err error) {
	s.doGetDocumentCommand <- path
	if subscribe {
		s.subscribe <- stream
	} else {
		s.subscribe <- nil
	}
	err, doc = <-s.errchan, (<-s.databaseResponse).(document.Document)
	return
}

// Modify a document at that path (used by document PATCH)
func (s databaseSystemAccessor) PatchDocumentCommand(command systemAccessor.PatchDocumentCommand) (attempted bool, err error) {
	s.doPatchDocumentCommand <- command
	err, attempted = <-s.errchan, (<-s.databaseResponse).(bool)
	return
}

// Delete an existing document (used by document DELETE)
func (s databaseSystemAccessor) DeleteDocumentCommand(path systemAccessor.GetPather) (err error) {
	s.doDeleteDocumentCommand <- path
	err = <-s.errchan
	<-s.databaseResponse
	return
}

// Add a document with a body to the collection (used by collection POST)
func (s databaseSystemAccessor) PostCollectionCommand(command systemAccessor.PutDocumentCommand) (name string, err error) {
	s.doPostCollectionCommand <- command
	err, name = <-s.errchan, (<-s.databaseResponse).(string)
	return
}

// Add a document with a body to the database (used by database POST)
func (s databaseSystemAccessor) PostDatabaseCommand(command systemAccessor.PutDocumentCommand) (name string, err error) {
	s.doPostDatabaseCommand <- command
	err, name = <-s.errchan, (<-s.databaseResponse).(string)
	return
}

// This function builds the collection of channels, and also spawns a
// handler goroutine that services requests on those channels
func NewDatabaseSystemAccessor(s *owlDB.System) databaseSystemAccessor {
	// Make channels that are all unbuffered, we rely on the blocking to synchronize commands and responses
	status := make(chan any)
	errchan := make(chan error)
	subscribe := make(chan systemAccessor.SseContext)
	doCreateDatabaseCommand := make(chan systemAccessor.GetPather)
	doCreateCollectionCommand := make(chan systemAccessor.GetPather)
	doDeleteDatabaseCommand := make(chan systemAccessor.GetPather)
	doDeleteDocumentCommand := make(chan systemAccessor.GetPather)
	doDeleteCollectionCommand := make(chan systemAccessor.GetPather)
	doGetDatabaseCommand := make(chan systemAccessor.GetCollectionCommand)
	doGetCollectionCommand := make(chan systemAccessor.GetCollectionCommand)
	doPutDocumentCommand := make(chan systemAccessor.PutDocumentCommand)
	doGetDocumentCommand := make(chan systemAccessor.GetPather)
	doPostDatabaseCommand := make(chan systemAccessor.PutDocumentCommand)
	doPostCollectionCommand := make(chan systemAccessor.PutDocumentCommand)
	doPatchDocumentCommand := make(chan systemAccessor.PatchDocumentCommand)

	// Spawn the servicer
	go func() {
		// Go forever
	currentCommand:
		for {
			// if there is an incoming command, service it and send the responses
			select {
			case command := <-doCreateDatabaseCommand:
				// Incoming: Path
				// Outgoing: Err
				err := s.CreateDatabase(command.GetPath()[1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil
			case command := <-doDeleteDatabaseCommand:
				// Incoming: Path
				// Outgoing: Err
				err := s.DeleteDatabase(command.GetPath()[1])
				if err != nil {
					errchan <- err
				} else {
					errchan <- nil
				}
				status <- nil
			case command := <-doCreateCollectionCommand:
				// Incoming: Path
				// Outgoing: Err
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
				// Incoming: Path
				// Outgoing: Err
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
				// Incoming: Path
				// Outgoing: Err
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
				// Incoming: Path, Subscription, Interval
				// Outgoing: Slice of Documents, Err
				subscriber := <-subscribe
				d, err := s.GetDatabase(command.GetPath()[1])
				docs := make([]document.Document, 0)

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
				// Incoming: Path, Subscription, Interval
				// Outgoing: Slice of Documents, Err
				subscriber := <-subscribe
				path := command.GetPath()
				c, err := s.FollowPathToCollection(path[1:])
				docs := make([]document.Document, 0)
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
				// Incoming: Path, Body, User, Timestamp
				// Outgoing: Status code, Err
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

				previouslyHere, err := col.UpdateDocument("/" + strings.Join(command.GetPath()[2:], "/"), name, command.GetContents(), command.GetUser(), command.GetTimestamp())
				errchan <- err
				status <- previouslyHere
			case command := <-doPostDatabaseCommand:
				// Incoming: Path, Body, User
				// Outgoing: Document name, Err
				path := command.GetPath()
				path = path[1:]
				dat, err := s.GetDatabase(path[0])
				if err != nil {
					errchan <- err
					status <- false
					continue currentCommand
				}
				name := HashStringToName(strings.Join(command.GetPath(), "") + fmt.Sprintf("%d", dat.NumDocs()))

				dat.UpdateDocument("/" + strings.Join(command.GetPath()[2:], "/")+name, name, command.GetContents(), command.GetUser(), 0)
				errchan <- nil
				status <- name
			case command := <-doPostCollectionCommand:
				// Incoming: Path, Body, User
				// Outgoing: Document name, Err
				path := command.GetPath()
				path = path[1:]
				col, err := s.FollowPathToCollection(path)
				if err != nil {
					errchan <- err
					status <- false
					continue currentCommand
				}
				name := HashStringToName(strings.Join(command.GetPath(), "") + fmt.Sprintf("%d", col.NumDocs()))

				col.UpdateDocument("/" + strings.Join(command.GetPath()[2:], "/")+name, name, command.GetContents(), command.GetUser(), 0)
				errchan <- nil
				status <- name
			case command := <-doGetDocumentCommand:
				// Incoming: Path, Subscription
				// Outgoing: Document, Err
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
				// Incoming: Path, Patch Commands, User
				// Outgoing: attempted, Err
				path := command.GetPath()
				var doc document.Document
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
	return databaseSystemAccessor{
		subscribe:                 subscribe,
		databaseResponse:          status,
		errchan:                   errchan,
		doCreateDatabaseCommand:   doCreateDatabaseCommand,
		doGetDatabaseCommand:      doGetDatabaseCommand,
		doPutDocumentCommand:      doPutDocumentCommand,
		doGetDocumentCommand:      doGetDocumentCommand,
		doCreateCollectionCommand: doCreateCollectionCommand,
		doGetCollectionCommand:    doGetCollectionCommand,
		doDeleteDatabaseCommand:   doDeleteDatabaseCommand,
		doDeleteCollectionCommand: doDeleteCollectionCommand,
		doDeleteDocumentCommand:   doDeleteDocumentCommand,
		doPostCollectionCommand:   doPostCollectionCommand,
		doPostDatabaseCommand:     doPostDatabaseCommand,
		doPatchDocumentCommand:    doPatchDocumentCommand,
	}
}
