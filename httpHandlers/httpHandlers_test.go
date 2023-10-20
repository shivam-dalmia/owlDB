package httpHandlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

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

func serve(skipList *skiplist.SkipList[string, *owlDB.Database], schema *jsonSchema.SchemaValidator, port int) (server http.Server) {
	auther := auth.NewEAuth()
	auther.LoadTokens("../auth/toks.json")
	router := httpHandlers.NewOwlDBRouter(
		PathParserFunc(pathparsing.ParsePath),
		databaseSystemAccessor.NewDatabaseSystemAccessor(owlDB.NewSystem(skipList,
			schema,
			subscribeabledocument.DocumentFactoryFunc(subscribeabledocument.MakeDocument))),
		auther)
	server.Handler = router
	server.Addr = fmt.Sprintf("localhost:%d", port)

	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			slog.Error("Server closed", "error", err)
		} else {
			slog.Info("Server closed", "error", err)
		}
	}()
	return
}

func testReq(port int, path string, meth string, body string, auth string, t *testing.T) (resp *http.Response, err error) {
	client := http.DefaultClient
	req, _ := http.NewRequest(meth, fmt.Sprintf("http://localhost:%d%s", port, path), strings.NewReader(body))
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", auth))
	req.Header.Add("content-type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		err = fmt.Errorf("Failed making request %s", err.Error())
		return
	}
	return
}

type testCommand struct {
	path           string
	method         string
	body           string
	expectedStatus int
	bodyValidator  func([]byte) error
}

func compareBytes(expected string) func([]byte) error {
	return func(got []byte) error {
		if bytes.Equal(got, []byte(expected)) {
			return nil
		} else {
			return fmt.Errorf("got %s, want %s", got, expected)
		}
	}
}

func compareGood() func([]byte) error {
	return func(got []byte) error {
		return nil
	}
}

func compareOr(funcs []func([]byte) error) func([]byte) error {
	return func(got []byte) error {
		var errors []error
		for _, f := range funcs {
			err := f(got)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			return nil
		}
		return fmt.Errorf("%s", errors)
	}
}

func compareDocs(expectedPath string, expectedBody string) func([]byte) error {
	return func(got []byte) error {
		var gotStruct struct {
			Path string          `json:"path"`
			Doc  json.RawMessage `json:"doc"`
			Meta any             `json:"meta"`
		}
		err := json.Unmarshal(got, &gotStruct)
		if err != nil {
			return err
		}
		if expectedBody != string(gotStruct.Doc) {
			return fmt.Errorf("Body wrong got %s wanted %s", gotStruct.Doc, expectedBody)
		}
		if expectedPath != gotStruct.Path {
			return fmt.Errorf("Path wrong got %s wanted %s", gotStruct.Path, expectedPath)
		}
		return nil
	}
}

func compareDocsList(expectedPaths []string, expectedBodies []string) func([]byte) error {
	return func(got []byte) error {
		var gotStructs []struct {
			Path string          `json:"path"`
			Doc  json.RawMessage `json:"doc"`
			Meta any             `json:"meta"`
		}
		json.Unmarshal(got, &gotStructs)

		if len(expectedBodies) != len(gotStructs) {
			return fmt.Errorf("Error same number docs not returned got: %s\n", gotStructs)
		}

		sort.Slice(gotStructs, func(i, j int) bool {
			return gotStructs[i].Path < gotStructs[j].Path
		})
		// t.Logf("%s", string(got))
		for i, gotStruct := range gotStructs {
			b, _ := json.Marshal(gotStruct)
			if err := compareDocs(expectedPaths[i], expectedBodies[i])(b); err != nil {
				return fmt.Errorf("Error in document %d: %s", i, err.Error())
			}
		}
		return nil
	}
}

func TestHttpSequences(t *testing.T) {
	var tests = []struct {
		name     string
		commands []testCommand
	}{
		{name: "Add a database",
			commands: []testCommand{
				{"/v1/database", "PUT", "{}}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database\"}")},
			},
		},
		{name: "Add a document",
			commands: []testCommand{
				{"/v1/db1", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db1\"}")},
				{"/v1/db1/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db1/doc\"}")},
			},
		},
		{name: "Add and get a document",
			commands: []testCommand{
				{"/v1/db2", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db2\"}")},
				{"/v1/db2/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db2/doc\"}")},
				{"/v1/db2/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"key\":\"value\"}")},
			},
		},
		{name: "Add and get documents",
			commands: []testCommand{
				{"/v1/db3", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db3\"}")},
				{"/v1/db3/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db3/doc\"}")},
				{"/v1/db3/doc2", "PUT", "{\"key\":\"value2\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db3/doc2\"}")},
				{"/v1/db3/", "GET", "", http.StatusOK, compareDocsList([]string{"/doc", "/doc2"}, []string{"{\"key\":\"value\"}", "{\"key\":\"value2\"}"})},
			},
		},
		{name: "Get a non existent document",
			commands: []testCommand{
				{"/v1/db4", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db4\"}")},
				{"/v1/db4/doc", "GET", "", http.StatusNotFound,
					compareBytes("\"not found\"")},
			},
		},
		{name: "Get a non existent document from a non existent database",
			commands: []testCommand{
				{"/v1/db5/doc", "GET", "", http.StatusNotFound,
					compareBytes("\"not found\"")},
			},
		},
		{name: "Get non existent documents from a non existent database",
			commands: []testCommand{
				{"/v1/db6/", "GET", "", http.StatusNotFound,
					compareBytes("\"not found\"")},
			},
		},
		{name: "Put document into a non existent database",
			commands: []testCommand{
				{"/v1/db7/doc", "PUT", "", http.StatusNotFound,
					compareBytes("\"unable to create/replace document: not found\"")},
			},
		},
		{name: "Put document into a non existent collection",
			commands: []testCommand{
				{"/v1/db70", "PUT", "", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db70\"}")},
				{"/v1/db70/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db70/doc\"}")},
				{"/v1/db70/doc/col/doc", "PUT", "", http.StatusNotFound,
					compareBytes("\"unable to create/replace document: not found\"")},
			},
		},
		{name: "Document creation and replacement give different codes",
			commands: []testCommand{
				{"/v1/db8", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db8\"}")},
				{"/v1/db8/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db8/doc\"}")},
				{"/v1/db8/doc", "PUT", "{\"key\":\"value2\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db8/doc\"}")},
			},
		},
		{name: "Add and get documents in multiple databases",
			commands: []testCommand{
				{"/v1/db9", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db9\"}")},
				{"/v1/db9", "PUT", "{}", http.StatusBadRequest,
					compareBytes("\"unable to create database, db9 already exists\"")},
				{"/v1/db9/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db9/doc\"}")},
				{"/v1/db9/doc2", "PUT", "{\"key\":\"value2\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db9/doc2\"}")},
				{"/v1/db10", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db10\"}")},
				{"/v1/db10/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db10/doc\"}")},
				{"/v1/db10/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"key\":\"value\"}")},
				{"/v1/db10/", "GET", "", http.StatusOK, compareDocsList([]string{"/doc"}, []string{"{\"key\":\"value\"}"})},
				{"/v1/db9/", "GET", "", http.StatusOK, compareDocsList([]string{"/doc", "/doc2"}, []string{"{\"key\":\"value\"}", "{\"key\":\"value2\"}"})},
			},
		},
		{name: "Patch a document with ObjectAdd",
			commands: []testCommand{
				{"/v1/db11", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db11\"}")},
				{"/v1/db11/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db11/doc\"}")},
				{"/v1/db11/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db11/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db11/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"a\":1,\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document with ArrayAdd",
			commands: []testCommand{
				{"/v1/db15", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db15\"}")},
				{"/v1/db15/doc", "PUT", "{\"a\":[]}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db15/doc\"}")},
				{"/v1/db15/doc", "PATCH", "[{\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,

					compareBytes("{\"uri\":\"/v1/db15/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db15/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"a\":[1]}")},
			},
		},
		{name: "Patch a document with Duplicate ArrayAdd",
			commands: []testCommand{
				{"/v1/db34", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db34\"}")},
				{"/v1/db34/doc", "PUT", "{\"a\":[]}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db34/doc\"}")},
				{"/v1/db34/doc", "PATCH", "[{\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db34/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db34/doc", "PATCH", "[{\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db34/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db34/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"a\":[1]}")},
			},
		},
		{name: "Patch a document with ArrayRemove",
			commands: []testCommand{
				{"/v1/db16", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db16\"}")},
				{"/v1/db16/doc", "PUT", "{\"a\":[1]}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db16/doc\"}")},
				{"/v1/db16/doc", "PATCH", "[{\"op\": \"ArrayRemove\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db16/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db16/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"a\":[]}")},
			},
		},
		{name: "Patch a document with ArrayRemove failure",
			commands: []testCommand{
				{"/v1/db17", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db17\"}")},
				{"/v1/db17/doc", "PUT", "{\"a\":\"[1]\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db17/doc\"}")},
				{"/v1/db17/doc", "PATCH", "[{\"op\": \"ArrayRemove\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db17/doc\",\"patchFailed\":true,\"message\":\"string is not a map or slice\"}")},
			},
		},
		{name: "Patch a document with many ObjectAdds",
			commands: []testCommand{
				{"/v1/db12", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db12\"}")},
				{"/v1/db12/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db12/doc\"}")},
				{"/v1/db12/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}, {\"op\": \"ObjectAdd\",\"path\": \"/b\",\"value\": 2}, {\"op\": \"ObjectAdd\",\"path\": \"/c\",\"value\": {\"obj\":1}}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db12/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db12/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/c/new\",\"value\": \"new\"}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db12/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db12/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"a\":1,\"b\":2,\"c\":{\"new\":\"new\",\"obj\":1},\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document with ObjectAdd and ArrayAdd",
			commands: []testCommand{
				{"/v1/db18", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db18\"}")},
				{"/v1/db18/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db18/doc\"}")},
				{"/v1/db18/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": []}, {\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": 2}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db18/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db18/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"a\":[2],\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document with ArrayAdd and ObjectAdd",
			commands: []testCommand{
				{"/v1/db19", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db19\"}")},
				{"/v1/db19/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db19/doc\"}")},
				{"/v1/db19/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": []}, {\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": {}}, {\"op\": \"ObjectAdd\",\"path\": \"/a/0/b\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db19/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db19/doc", "GET", "", http.StatusOK, compareDocs("/doc", "{\"a\":[{\"b\":1}],\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document malformed request",
			commands: []testCommand{
				{"/v1/db13", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db13\"}")},
				{"/v1/db13/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db13/doc\"}")},
				{"/v1/db13/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": }]", http.StatusBadRequest,
					compareBytes("\"Malformed Request\"")},
			},
		},
		{name: "Patch a document bad json pointer",
			commands: []testCommand{
				{"/v1/db14", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db14\"}")},
				{"/v1/db14/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db14/doc\"}")},
				{"/v1/db14/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a/b\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db14/doc\",\"patchFailed\":true,\"message\":\"key a not in map\"}")},
			},
		},
		{name: "Patch a document that dosen't exist",
			commands: []testCommand{
				{"/v1/db20", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db20\"}")},
				{"/v1/db20/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusNotFound,
					compareBytes("\"not found\"")},
			},
		},
		{name: "Patch a document in a nonexistent database",
			commands: []testCommand{
				{"/v1/db21/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusNotFound,
					compareBytes("\"not found\"")},
			},
		},
		{name: "Add a collection",
			commands: []testCommand{
				{"/v1/db22", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db22\"}")},
				{"/v1/db22/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db22/doc\"}")},
				{"/v1/db22/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db22/doc/col\"}")},
			},
		},
		{name: "Add a document to a collection",
			commands: []testCommand{
				{"/v1/db23", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db23\"}")},
				{"/v1/db23/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db23/doc\"}")},
				{"/v1/db23/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db23/doc/col\"}")},
				{"/v1/db23/doc/col/doc1", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db23/doc/col/doc1\"}")},
			},
		},
		{name: "Add a document to a collection and get it",
			commands: []testCommand{
				{"/v1/db24", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db24\"}")},
				{"/v1/db24/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db24/doc\"}")},
				{"/v1/db24/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db24/doc/col\"}")},
				{"/v1/db24/doc/col/doc1", "PUT", "{\"k\":\"v\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db24/doc/col/doc1\"}")},
				{"/v1/db24/doc/col/doc1", "GET", "{}", http.StatusOK, compareDocs("/doc/col/doc1", "{\"k\":\"v\"}")},
			},
		},
		{name: "Add documents to a collection and get them",
			commands: []testCommand{
				{"/v1/db25", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db25\"}")},
				{"/v1/db25/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db25/doc\"}")},
				{"/v1/db25/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db25/doc/col\"}")},
				{"/v1/db25/doc/col/doc1", "PUT", "{\"k\":\"v\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db25/doc/col/doc1\"}")},
				{"/v1/db25/doc/col/doc2", "PUT", "{\"k\":\"v2\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db25/doc/col/doc2\"}")},
				{"/v1/db25/doc/col/doc3", "PUT", "{\"k\":\"v3\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db25/doc/col/doc3\"}")},
				{"/v1/db25/doc/col/", "GET", "{}", http.StatusOK, compareDocsList([]string{"/doc/col/doc1", "/doc/col/doc2", "/doc/col/doc3"}, []string{"{\"k\":\"v\"}", "{\"k\":\"v2\"}", "{\"k\":\"v3\"}"})},
			},
		},
		{name: "Add documents to collections and get them",
			commands: []testCommand{
				{"/v1/db26", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26\"}")},
				{"/v1/db26/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc\"}")},
				{"/v1/db26/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col\"}")},
				{"/v1/db26/doc/col/doc1", "PUT", "{\"k\":\"v\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col/doc1\"}")},
				{"/v1/db26/doc/col2/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col2\"}")},
				{"/v1/db26/doc/col/doc1", "GET", "{}", http.StatusOK, compareDocs("/doc/col/doc1", "{\"k\":\"v\"}")},
				{"/v1/db26/doc/col2/doc2", "PUT", "{\"k\":\"v2\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col2/doc2\"}")},
				{"/v1/db26/doc/col/doc3", "PUT", "{\"k\":\"v3\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col/doc3\"}")},
				{"/v1/db26/doc/col2/doc1", "PUT", "{\"k\":\"v\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col2/doc1\"}")},
				{"/v1/db26/doc/col/doc2", "PUT", "{\"k\":\"v2\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col/doc2\"}")},
				{"/v1/db26/doc/col/", "GET", "{}", http.StatusOK, compareDocsList([]string{"/doc/col/doc1", "/doc/col/doc2", "/doc/col/doc3"}, []string{"{\"k\":\"v\"}", "{\"k\":\"v2\"}", "{\"k\":\"v3\"}"})},
				{"/v1/db26/doc/col2/doc3", "PUT", "{\"k\":\"v3\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db26/doc/col2/doc3\"}")},
				{"/v1/db26/doc/col2/", "GET", "{}", http.StatusOK, compareDocsList([]string{"/doc/col2/doc1", "/doc/col2/doc2", "/doc/col2/doc3"}, []string{"{\"k\":\"v\"}", "{\"k\":\"v2\"}", "{\"k\":\"v3\"}"})},
			},
		},
		{name: "Add and get and delete documents",
			commands: []testCommand{
				{"/v1/db27", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db27\"}")},
				{"/v1/db27/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db27/doc\"}")},
				{"/v1/db27/doc2", "PUT", "{\"key\":\"value2\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db27/doc2\"}")},
				{"/v1/db27/", "GET", "", http.StatusOK, compareDocsList([]string{"/doc", "/doc2"}, []string{"{\"key\":\"value\"}", "{\"key\":\"value2\"}"})},
				{"/v1/db27/doc", "DELETE", "", http.StatusNoContent,
					compareBytes("")},
				{"/v1/db27/doc", "GET", "", http.StatusNotFound,
					compareBytes("\"not found\"")},
				{"/v1/db27/", "GET", "", http.StatusOK, compareDocsList([]string{"/doc2"}, []string{"{\"key\":\"value2\"}"})},
				{"/v1/db27/doc", "DELETE", "", http.StatusNotFound,
					compareBytes("\"unable to remove document, doc not found\"")},
			},
		},
		{name: "Add and get and delete documents and collections",
			commands: []testCommand{
				{"/v1/db28", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db28\"}")},
				{"/v1/db28/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db28/doc\"}")},
				{"/v1/db28/doc/col/", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db28/doc/col\"}")},
				{"/v1/db28/doc/col/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db28/doc/col/doc\"}")},
				{"/v1/db28/doc/col/doc", "GET", "{}", http.StatusOK, compareDocs("/doc/col/doc", "{\"key\":\"value\"}")},
				{"/v1/db28/doc/col/", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
				{"/v1/db28/doc/col/doc", "GET", "{}", http.StatusNotFound,
					compareBytes("\"not found\"")},
				{"/v1/db28/doc/col/doc", "PUT", "{\"key\":\"value\"}", http.StatusNotFound,
					compareBytes("\"unable to create/replace document: not found\"")},
				{"/v1/db28/doc", "GET", "{}", http.StatusOK, compareDocs("/doc", "{\"key\":\"value\"}")},
			},
		},
		{name: "Add and get and delete documents and collections and databases",
			commands: []testCommand{
				{"/v1/db29", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db29\"}")},
				{"/v1/db29/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db29/doc\"}")},
				{"/v1/db29/doc/col/", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db29/doc/col\"}")},
				{"/v1/db29/doc/col/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db29/doc/col/doc\"}")},
				{"/v1/db29/doc/col/doc", "GET", "{}", http.StatusOK, compareDocs("/doc/col/doc", "{\"key\":\"value\"}")},
				{"/v1/db29/doc/col/", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
				{"/v1/db29/doc/col/doc", "GET", "{}", http.StatusNotFound,
					compareBytes("\"not found\"")},
				{"/v1/db29/doc/col/doc", "PUT", "{\"key\":\"value\"}", http.StatusNotFound,
					compareBytes("\"unable to create/replace document: not found\"")},
				{"/v1/db29/doc", "GET", "{}", http.StatusOK, compareDocs("/doc", "{\"key\":\"value\"}")},
				{"/v1/db29", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
				{"/v1/db29/doc/col/doc", "GET", "{}", http.StatusNotFound,
					compareBytes("\"not found\"")},
				{"/v1/db29/doc/col/doc", "PUT", "{\"key\":\"value\"}", http.StatusNotFound,
					compareBytes("\"unable to create/replace document: not found\"")},
				{"/v1/db29/doc", "GET", "{}", http.StatusNotFound,
					compareBytes("\"not found\"")},
			},
		},
		{name: "Post and get a document",
			commands: []testCommand{
				{"/v1/db30", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db30\"}")},
				{"/v1/db30/", "POST", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db30/SYXCUPD2CATA_2GUSZ6CJ\"}")},
				{"/v1/db30/SYXCUPD2CATA_2GUSZ6CJ", "GET", "", http.StatusOK, compareDocs("/SYXCUPD2CATA_2GUSZ6CJ", "{\"key\":\"value\"}")},
			},
		},
		{name: "Post and get documents",
			commands: []testCommand{
				{"/v1/db31", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db31\"}")},
				{"/v1/db31/", "POST", "{\"key\":\"value\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db31/S4QK4WW64RAA_PL5GUXD4\"}")},
				{"/v1/db31/", "POST", "{\"key\":\"value2\"}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db31/5HI3PGE2HZGA_TCXT7HV3\"}")},
				{"/v1/db31/", "GET", "", http.StatusOK, compareDocsList([]string{"/5HI3PGE2HZGA_TCXT7HV3", "/S4QK4WW64RAA_PL5GUXD4"}, []string{"{\"key\":\"value2\"}", "{\"key\":\"value\"}"})},
			},
		},
		{name: "Add and get documents with interval",
			commands: []testCommand{
				{"/v1/db32", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db32\"}")},
				{"/v1/db32/aoc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db32/aoc\"}")},
				{"/v1/db32/boc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db32/boc\"}")},
				{"/v1/db32/coc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db32/coc\"}")},
				{"/v1/db32/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db32/doc\"}")},
				{"/v1/db32/", "GET", "", http.StatusOK, compareDocsList([]string{"/aoc", "/boc", "/coc", "/doc"}, []string{"{}", "{}", "{}", "{}"})},
				{"/v1/db32/?interval=[,]", "GET", "", http.StatusOK, compareDocsList([]string{"/aoc", "/boc", "/coc", "/doc"}, []string{"{}", "{}", "{}", "{}"})},
				{"/v1/db32/?interval=[boc,]", "GET", "", http.StatusOK, compareDocsList([]string{"/boc", "/coc", "/doc"}, []string{"{}", "{}", "{}"})},
				{"/v1/db32/?interval=[,coc]", "GET", "", http.StatusOK, compareDocsList([]string{"/aoc", "/boc", "/coc"}, []string{"{}", "{}", "{}"})},
				{"/v1/db32/?interval=[aoc,coc]", "GET", "", http.StatusOK, compareDocsList([]string{"/aoc", "/boc", "/coc"}, []string{"{}", "{}", "{}"})},
				{"/v1/db32/?interval=[aoc,cob]", "GET", "", http.StatusOK, compareDocsList([]string{"/aoc", "/boc"}, []string{"{}", "{}"})},
				{"/v1/db32/?interval=[aoc,cod]", "GET", "", http.StatusOK, compareDocsList([]string{"/aoc", "/boc", "/coc"}, []string{"{}", "{}", "{}"})},
			},
		},
		{name: "Add and get documents with interval",
			commands: []testCommand{
				{"/v1/db33", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db33\"}")},
				{"/v1/db33/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db33/doc\"}")},
				{"/v1/db33/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db33/doc/col\"}")},
				{"/v1/db33/doc/col/aoc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db33/doc/col/aoc\"}")},
				{"/v1/db33/doc/col/boc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db33/doc/col/boc\"}")},
				{"/v1/db33/doc/col/coc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db33/doc/col/coc\"}")},
				{"/v1/db33/doc/col/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db33/doc/col/doc\"}")},
				{"/v1/db33/doc/col/", "GET", "", http.StatusOK, compareDocsList([]string{"/doc/col/aoc", "/doc/col/boc", "/doc/col/coc", "/doc/col/doc"}, []string{"{}", "{}", "{}", "{}"})},
				{"/v1/db33/doc/col/?interval=[,]", "GET", "", http.StatusOK, compareDocsList([]string{"/doc/col/aoc", "/doc/col/boc", "/doc/col/coc", "/doc/col/doc"}, []string{"{}", "{}", "{}", "{}"})},
				{"/v1/db33/doc/col/?interval=[boc,]", "GET", "", http.StatusOK, compareDocsList([]string{"/doc/col/boc", "/doc/col/coc", "/doc/col/doc"}, []string{"{}", "{}", "{}"})},
				{"/v1/db33/doc/col/?interval=[,coc]", "GET", "", http.StatusOK, compareDocsList([]string{"/doc/col/aoc", "/doc/col/boc", "/doc/col/coc"}, []string{"{}", "{}", "{}"})},
				{"/v1/db33/doc/col/?interval=[aoc,coc]", "GET", "", http.StatusOK, compareDocsList([]string{"/doc/col/aoc", "/doc/col/boc", "/doc/col/coc"}, []string{"{}", "{}", "{}"})},
				{"/v1/db33/doc/col/?interval=[aoc,cob]", "GET", "", http.StatusOK, compareDocsList([]string{"/doc/col/aoc", "/doc/col/boc"}, []string{"{}", "{}"})},
				{"/v1/db33/doc/col/?interval=[aoc,cod]", "GET", "", http.StatusOK, compareDocsList([]string{"/doc/col/aoc", "/doc/col/boc", "/doc/col/coc"}, []string{"{}", "{}", "{}"})},
			},
		},
		{name: "Put a doc with bad time stamp",
			commands: []testCommand{
				{"/v1/db35", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db35\"}")},
				{"/v1/db35/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db35/doc\"}")},
				{"/v1/db35/doc?timestamp=200", "PUT", "{}", http.StatusBadRequest, compareGood()},
			},
		},
		{name: "Put a nonexistent doc with any time stamp",
			commands: []testCommand{
				{"/v1/db36", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db36\"}")},
				{"/v1/db36/doc?timestamp=200", "PUT", "{}", http.StatusNotFound, compareGood()},
			},
		},
	}
	port := 8085
	schemaFileName := "./schemaEmpty.json"
	schema, _ := jsonSchema.NewSchema(schemaFileName)
	skipList := skiplist.New[string, *owlDB.Database]()
	server := serve(skipList, schema, port)
	defer server.Close()

	for _, ltt := range tests {
		t.Run(ltt.name, func(t *testing.T) {
			local_commands := ltt.commands
			t.Parallel()
			for j, tt := range local_commands {
				err := fmt.Errorf("")
				var ans *http.Response
				for err != nil {
					ans, err = testReq(port, tt.path, tt.method, tt.body, "bakercomesfirst", t)
				}
				if ans.StatusCode != tt.expectedStatus {
					t.Errorf("STEP %d: STATUS CODE WRONG: got %s, want %d", j, ans.Status, tt.expectedStatus)
				}
				body, _ := io.ReadAll(ans.Body)
				if err := tt.bodyValidator(body); err != nil {
					t.Errorf("STEP %d: RETURN BODY WRONG: %s", j, err.Error())
				}
			}
		})
	}
}

func TestHttpSequencesWithHighConcurrency(t *testing.T) {
	var tests = []struct {
		name     string
		commands []testCommand
	}{
		{name: "Setup Database",
			commands: []testCommand{
				{"/v1/db", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db\"}")},
				{"/v1/db/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc\"}")},
				{"/v1/db/doc2", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc2\"}")},
				{"/v1/db/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc/col\"}")},
				{"/v1/db/doc2/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc2/col\"}")},
				{"/v1/db/doc/col2/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc/col2\"}")},
				{"/v1/db/doc2/col2/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc2/col2\"}")},
				{"/v1/db/doc/col/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc/col/doc\"}")},
				{"/v1/db/doc2/col/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc2/col/doc\"}")},
				{"/v1/db/doc/col2/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc/col2/doc\"}")},
				{"/v1/db/doc2/col2/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/db/doc2/col2/doc\"}")},
			},
		},
		{name: "Put doc",
			commands: []testCommand{
				{"/v1/db/doc", "PUT", "{\"k\":\"v\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db/doc\"}")},
			},
		},
		{name: "Put doc empty",
			commands: []testCommand{
				{"/v1/db/doc", "PUT", "{}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db/doc\"}")},
			},
		},
		{name: "Patch doc",
			commands: []testCommand{
				{"/v1/db/doc", "PATCH", "[" +
					"{" +
					"\"op\": \"ObjectAdd\"," +
					"\"path\": \"/a\"," +
					"\"value\": []" +
					"}," +
					"{" +
					"\"op\": \"ArrayAdd\"," +
					"\"path\": \"/a\"," +
					"\"value\": 3" +
					"}" +
					"]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/db/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
			},
		},
		{name: "Get doc",
			commands: []testCommand{
				{"/v1/db/doc", "GET", "", http.StatusOK, compareOr([]func([]byte) error{compareDocs("/doc", "{\"k\":\"v\"}"), compareDocs("/doc", "{}"), compareDocs("/doc", "{\"a\":[3],\"k\":\"v\"}"), compareDocs("/doc", "{\"a\":[3]}")})},
			},
		},
	}
	port := 8082
	schemaFileName := "./schemaEmpty.json"
	schema, _ := jsonSchema.NewSchema(schemaFileName)
	skipList := skiplist.New[string, *owlDB.Database]()
	server := serve(skipList, schema, port)
	defer server.Close()

	for i, ltt := range tests {
		runs := 1
		if i != 0 {
			runs = 10
		}
		for r := 0; r < runs; r += 1 {
			t.Run(ltt.name, func(t *testing.T) {
				local_commands := ltt.commands
				if i != 0 { //setup
					t.Parallel()
					time.Sleep(time.Millisecond * time.Duration(rand.Int()%2000))
				}
				for j, tt := range local_commands {
					var ans *http.Response
					err := fmt.Errorf("")
					for err != nil {
						ans, err = testReq(port, tt.path, tt.method, tt.body, "bakercomesfirst", t)
					}
					if ans.StatusCode != tt.expectedStatus {
						t.Errorf("STEP %d: STATUS CODE WRONG: got %s, want %d", j, ans.Status, tt.expectedStatus)
					}
					body, _ := io.ReadAll(ans.Body)
					if err := tt.bodyValidator(body); err != nil {
						t.Errorf("STEP %d: RETURN BODY WRONG: %s", j, err.Error())
					}
				}
			})
		}
	}
}

type subCommand struct {
	path           string
	method         string
	body           string
	expectedStatus int
	bodyValidator  func([]byte) error
}

func TestHttpSubscriptions(t *testing.T) {
	var tests = []struct {
		name           string
		commands       []subCommand
		expectedSubLog func([]byte) error
	}{
		{name: "Subscribe to Document",
			commands: []subCommand{
				{"/v1/database0", "PUT", "{}}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database0\"}")},
				{"/v1/database0/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database0/doc\"}")},
				{"/v1/database0/doc?mode=subscribe", "GET", "{}", http.StatusOK, compareDocs("/doc", "{}")},
			},
			expectedSubLog: compareDocsList([]string{"/doc"}, []string{"{}"}),
		},
		{name: "Subscribe to Document",
			commands: []subCommand{
				{"/v1/database", "PUT", "{}}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database\"}")},
				{"/v1/database/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database/doc\"}")},
				{"/v1/database/doc", "GET", "{}", http.StatusOK, compareDocs("/doc", "{}")},
				{"/v1/database/doc?mode=subscribe", "GET", "{}", http.StatusOK,
					compareBytes("")},
				{"/v1/database/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database/doc\"}")},
				{"/v1/database/doc", "PUT", "{\"x\":\"x1\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database/doc\"}")},
				{"/v1/database/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database/doc\"}")},
				{"/v1/database/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/database/doc", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
			},
			expectedSubLog: compareDocsList([]string{"/doc", "/doc", "/doc", "/doc", "/doc", "delete"},
				[]string{"{}", "{\"x\":\"x\"}", "{\"x\":\"x1\"}", "{\"x\":\"x\"}", `{"a":1,"x":"x"}`, "\"/doc\""}),
		},
		{name: "Subscribe to a Database",
			commands: []subCommand{
				{"/v1/database2", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database2\"}")},
				{"/v1/database2/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database2/doc\"}")},
				{"/v1/database2/doc2", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database2/doc2\"}")},
				{"/v1/database2/?mode=subscribe", "GET", "{}", http.StatusOK,
					compareBytes("")},
				{"/v1/database2/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database2/doc\"}")},
				{"/v1/database2/doc", "PUT", "{\"x\":\"x1\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database2/doc\"}")},
				{"/v1/database2/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database2/doc\"}")},
				{"/v1/database2/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database2/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/database2/doc", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
			},
			expectedSubLog: compareDocsList([]string{"/doc", "/doc", "/doc", "/doc", "/doc", "/doc2", "delete"},
				[]string{"{}", "{\"x\":\"x\"}", "{\"x\":\"x1\"}", "{\"x\":\"x\"}", `{"a":1,"x":"x"}`, "{}", `"/doc"`}),
		},
		{name: "Subscribe to a collection",
			commands: []subCommand{
				{"/v1/database3", "PUT", "{}}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database3\"}")},
				{"/v1/database3/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database3/doc\"}")},
				{"/v1/database3/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database3/doc/col\"}")},
				{"/v1/database3/doc/col/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database3/doc/col/doc\"}")},
				{"/v1/database3/doc/col/doc2", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database3/doc/col/doc2\"}")},
				{"/v1/database3/doc/col/?mode=subscribe", "GET", "{}", http.StatusOK,
					compareBytes("")},
				{"/v1/database3/doc/col/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database3/doc/col/doc\"}")},
				{"/v1/database3/doc/col/doc", "PUT", "{\"x\":\"x1\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database3/doc/col/doc\"}")},
				{"/v1/database3/doc/col/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database3/doc/col/doc\"}")},
				{"/v1/database3/doc/col/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database3/doc/col/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/database3/doc/col/doc", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
				{"/v1/database3/doc/col/doc", "DELETE", "{}", http.StatusNotFound,
					compareBytes(`"unable to remove document, doc not found"`)},
			},
			expectedSubLog: compareDocsList([]string{"/doc/col/doc", "/doc/col/doc", "/doc/col/doc", "/doc/col/doc", "/doc/col/doc", "/doc/col/doc2", "delete"},
				[]string{"{}", "{\"x\":\"x\"}", "{\"x\":\"x1\"}", "{\"x\":\"x\"}", `{"a":1,"x":"x"}`, "{}", `"/doc/col/doc"`}),
		},
		{name: "Subscribe to a collection with interval",
			commands: []subCommand{
				{"/v1/database4", "PUT", "{}}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database4\"}")},
				{"/v1/database4/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database4/doc\"}")},
				{"/v1/database4/doc/col/", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database4/doc/col\"}")},
				{"/v1/database4/doc/col/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database4/doc/col/doc\"}")},
				{"/v1/database4/doc/col/doc2", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database4/doc/col/doc2\"}")},
				{"/v1/database4/doc/col/?mode=subscribe&interval=[doc1,]", "GET", "{}", http.StatusOK,
					compareBytes("")},
				{"/v1/database4/doc/col/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database4/doc/col/doc\"}")},
				{"/v1/database4/doc/col/doc", "PUT", "{\"x\":\"x1\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database4/doc/col/doc\"}")},
				{"/v1/database4/doc/col/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database4/doc/col/doc\"}")},
				{"/v1/database4/doc/col/doc", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
			},
			expectedSubLog: compareDocsList([]string{"/doc/col/doc2"},
				[]string{"{}"}),
		},
		{name: "Subscribe to a Database",
			commands: []subCommand{
				{"/v1/database5", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database5\"}")},
				{"/v1/database5/?mode=subscribe", "GET", "{}", http.StatusOK,
					compareBytes("")},
				{"/v1/database5/doc", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database5/doc\"}")},
				{"/v1/database5/doc2", "PUT", "{}", http.StatusCreated,
					compareBytes("{\"uri\":\"/v1/database5/doc2\"}")},
				{"/v1/database5/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database5/doc\"}")},
				{"/v1/database5/doc", "PUT", "{\"x\":\"x1\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database5/doc\"}")},
				{"/v1/database5/doc", "PUT", "{\"x\":\"x\"}", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database5/doc\"}")},
				{"/v1/database5/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK,
					compareBytes("{\"uri\":\"/v1/database5/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/database5/doc", "DELETE", "{}", http.StatusNoContent,
					compareBytes("")},
			},
			expectedSubLog: compareDocsList([]string{"/doc", "/doc", "/doc", "/doc", "/doc", "/doc2", "delete"},
				[]string{"{}", "{\"x\":\"x\"}", "{\"x\":\"x1\"}", "{\"x\":\"x\"}", `{"a":1,"x":"x"}`, "{}", `"/doc"`}),
		},
	}
	port := 8081
	schemaFileName := "./schemaEmpty.json"
	schema, _ := jsonSchema.NewSchema(schemaFileName)
	skipList := skiplist.New[string, *owlDB.Database]()
	server := serve(skipList, schema, port)
	defer server.Close()

	for _, ltt := range tests {
		t.Run(ltt.name, func(t *testing.T) {
			local_commands := ltt.commands
			expectedLog := ltt.expectedSubLog
			subLog := make([][]byte, 0)
			// t.Parallel()
			for j, tt := range local_commands {
				var ans *http.Response
				err := fmt.Errorf("")
				for err != nil {
					ans, err = testReq(port, tt.path, tt.method, tt.body, "bakercomesfirst", t)
				}

				if ans.StatusCode != tt.expectedStatus {
					t.Errorf("STEP %d: STATUS CODE WRONG: got %s, want %d", j, ans.Status, tt.expectedStatus)
				}

				if strings.Contains(tt.path, "mode=subscribe") {
					go func() {
						for {
							data := make([]byte, 1024)
							_, err := ans.Body.Read(data)
							if err != nil {
								slog.Error(err.Error())
							}
							events := strings.SplitAfter(string(data), "\n\n")
							for _, e := range events {
								subLog = append(subLog, []byte(e))
							}
						}
					}()
					continue
				}

				body, _ := io.ReadAll(ans.Body)
				if err := tt.bodyValidator(body); err != nil {
					t.Errorf("STEP %d: RETURN BODY WRONG: %s", j, err.Error())
				}
			}
			time.Sleep(10 * time.Millisecond)
			var docs []string = make([]string, 0)
			docs = append(docs, "[")
			delete := regexp.MustCompile(`delete`)
			r := regexp.MustCompile(`data: (.*)`)
			fmt.Printf("\n%s\n\n", subLog)
			for _, s := range subLog {

				match := r.FindSubmatch(s)
				if match == nil {
					continue
				}
				if delete.Match(s) {
					docs = append(docs, fmt.Sprintf("{\"path\":\"delete\", \"doc\":%s, \"meta\":{}}", match[1]))
					// fmt.Println(docs)
				} else {
					docs = append(docs, string(match[1]))
				}
				docs = append(docs, ",")
			}
			docs[len(docs)-1] = "]"

			if err := expectedLog([]byte(strings.Join(docs, ""))); err != nil {
				t.Errorf("Events don't match %s", err.Error())
			}
		})
	}
}
