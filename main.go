// Main injects dependencies and builds the component tree, than starts the server
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/auth"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/httpHandlers"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonSchema"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/databaseSystemAccessor"
	subscribeabledocument "github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/subscribeable_document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/pathparsing"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

type PathParserFunc func(pathname string) ([]string, error)

func (p PathParserFunc) ParsePath(pathname string) ([]string, error) {
	return p(pathname)
}

func main() {

	var server http.Server
	var port int
	var err error
	// Your code goes here.
	var schemaFileName string
	var tokenFileName string

	var pFlag = flag.Int("p", 3318, "port to listen on")
	flag.StringVar(&schemaFileName, "s", "", "JSON schema file that must be used to validate all documents in the database")
	flag.StringVar(&tokenFileName, "t", "", "JSON file that contains a single JSON object mapping string user names to string tokens")
	flag.Parse()

	port = *pFlag

	schema, err := jsonSchema.NewSchema(schemaFileName)
	if err != nil {
		slog.Error(err.Error())
		return
	}
	systemSkipList := skiplist.New[string, *owlDB.Database]()
	auther := auth.NewEAuth()
	auther.LoadTokens(tokenFileName)
	router := httpHandlers.NewOwlDBRouter(PathParserFunc(pathparsing.ParsePath),
		databaseSystemAccessor.NewDatabaseSystemAccessor(owlDB.NewSystem(systemSkipList, schema, subscribeabledocument.DocumentFactoryFunc(subscribeabledocument.MakeDocument))), auther)
	server.Handler = router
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
