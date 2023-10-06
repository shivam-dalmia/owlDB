// This file is a skeleton for your project. You should replace this
// comment with true documentation.

package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/httpHandlers"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonSchema"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/systemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/pathparsing"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

type PathParserFunc func(pathname string) ([]string, error)

func (p PathParserFunc) ParsePath(pathname string) ([]string, error) {
	return p(pathname)
}

type DocumentFactoryFunc func(string, []byte, string) IDocument.IDocument

func (d DocumentFactoryFunc) NewDocument(path string, contents []byte, user string) IDocument.IDocument {
	return d(path, contents, user)
}

func MakeDocument(path string, contents []byte, user string) IDocument.IDocument {
	var doc document.Document
	doc.SetContents(contents, user)
	doc.SetRelativePath(path, user)
	return &doc
}

func main() {

	logOpts := &slog.HandlerOptions{
		Level: slog.LevelError,
	}
	handler := slog.NewTextHandler(os.Stdout, logOpts)
	logger := slog.New(handler)
	slog.SetDefault(logger)

	var server http.Server
	var port int
	var err error
	// Your code goes here.
	var schemaFileName string

	var pFlag = flag.Int("p", 3318, "port to listen on")
	flag.StringVar(&schemaFileName, "s", "", "JSON schema file that must be used to validate all documents in the database")
	var _ = flag.String("t", "", "JSON file that contains a single JSON object mapping string user names to string tokens")
	flag.Parse()

	port = *pFlag

	schema, err := jsonSchema.NewSchema(schemaFileName)
	if err != nil {
		slog.Error(err.Error())
	}
	systemSkipList := skiplist.New[string, *owlDB.Database]()
	server.Handler = httpHandlers.NewOwlDBRouter(PathParserFunc(pathparsing.ParsePath),
		systemAccessor.NewDatabaseSystemAccessor(owlDB.NewSystem(systemSkipList, schema, document.DocumentFactoryFunc(document.MakeDocument))))
	server.Addr = fmt.Sprintf("localhost:%d", port)
	// The following code should go last and remain unchanged.
	// Note that you must actually initialize 'server' and 'port'
	// before this.

	// signal.Notify requires the channel to be buffered
	ctrlc := make(chan os.Signal, 1)
	signal.Notify(ctrlc, os.Interrupt, syscall.SIGTERM)
	go func() {
		// Wait for Ctrl-C signal
		<-ctrlc
		server.Close()
	}()

	// Start server
	slog.Info("Listening", "port", port)
	err = server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		slog.Error("Server closed", "error", err)
	} else {
		slog.Info("Server closed", "error", err)
	}
}
