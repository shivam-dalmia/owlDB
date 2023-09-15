package httpHandlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/httpHandlers"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/systemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/pathparsing"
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

func serve(port int) (server http.Server) {
	server.Handler = httpHandlers.MakeOwlDBMux(PathParserFunc(pathparsing.ParsePath), systemAccessor.NewDatabaseSystemAccessor(owlDB.NewSystem(DocumentFactoryFunc(MakeDocument))))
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

func testReq(port int, path string, meth string, body string, auth string, t *testing.T) (resp *http.Response) {
	client := http.DefaultClient
	req, _ := http.NewRequest(meth, fmt.Sprintf("http://localhost:%d%s", port, path), strings.NewReader(body))
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", auth))
	req.Header.Add("content-type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Error("Failed making request")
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
func compareDocs(expectedPath string, expectedBody string) func([]byte) error {
	return func(got []byte) error {
		var gotStruct struct {
			Path string `json:"path"`
			Doc  string `json:"doc"`
			Meta any    `json:"meta"`
		}
		json.Unmarshal(got, &gotStruct)
		myStruct := struct {
			Path string `json:"path"`
			Doc  string `json:"doc"`
			Meta any    `json:"meta"`
		}{expectedPath, expectedBody, nil}

		if myStruct.Doc != gotStruct.Doc {
			return fmt.Errorf("Body wrong got %s wanted %s", gotStruct.Doc, myStruct.Doc)
		}
		if myStruct.Path != gotStruct.Path {
			return fmt.Errorf("Path wrong got %s wanted %s", gotStruct.Path, myStruct.Path)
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
				{"/v1/database", "PUT", "{}}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/database\"}")},
			},
		},
		{name: "Add a document",
			commands: []testCommand{
				{"/v1/db", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db\"}")},
				{"/v1/db/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db/doc\"}")},
			},
		},
		{name: "Add and get a document",
			commands: []testCommand{
				{"/v1/db", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db\"}")},
				{"/v1/db/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db/doc\"}")},
				{"/v1/db/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"key\":\"value\"}")},
			},
		},
		{name: "Add and get documents",
			commands: []testCommand{
				{"/v1/db", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db\"}")},
				{"/v1/db/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db/doc\"}")},
				{"/v1/db/doc2", "PUT", "{\"key\":\"value2\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db/doc2\"}")},
				{"/v1/db/", "GET", "", http.StatusOK, func(got []byte) error {
					var gotStructs []struct {
						Path string `json:"path"`
						Doc  string `json:"doc"`
						Meta any    `json:"meta"`
					}
					json.Unmarshal(got, &gotStructs)
					sort.Slice(gotStructs, func(i, j int) bool {
						return gotStructs[i].Path < gotStructs[j].Path
					})
					// t.Logf("%s", string(got))
					expectedPaths := []string{"doc", "doc2"}
					expectedBodys := []string{"{\"key\":\"value\"}", "{\"key\":\"value2\"}"}
					for i, gotStruct := range gotStructs {
						b, _ := json.Marshal(gotStruct)
						if err := compareDocs(expectedPaths[i], expectedBodys[i])(b); err != nil {
							return fmt.Errorf("Error in document %d: %s", i, err.Error())
						}
					}
					return nil
				}},
			},
		},
		{name: "Get a non existent document",
			commands: []testCommand{
				{"/v1/db", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db\"}")},
				{"/v1/db/doc", "GET", "", http.StatusNotFound, compareBytes("document does not exist")},
			},
		},
		{name: "Get a non existent document from a non existent database",
			commands: []testCommand{
				{"/v1/db/doc", "GET", "", http.StatusNotFound, compareBytes("database does not exist")},
			},
		},
		{name: "Get non existent documents from a non existent database",
			commands: []testCommand{
				{"/v1/db/", "GET", "", http.StatusNotFound, compareBytes("database does not exist")},
			},
		},
		{name: "Put document into a non existent database",
			commands: []testCommand{
				{"/v1/db/doc", "PUT", "", http.StatusBadRequest, compareBytes("database does not exist")},
			},
		},
		{name: "Document creation and replacement give different codes",
			commands: []testCommand{
				{"/v1/db", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db\"}")},
				{"/v1/db/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db/doc\"}")},
				{"/v1/db/doc", "PUT", "{\"key\":\"value2\"}", http.StatusOK, compareBytes("{\"uri\":\"/v1/db/doc\"}")},
			},
		},
		{name: "Add and get documents in multiple databases",
			commands: []testCommand{
				{"/v1/db", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db\"}")},
				{"/v1/db", "PUT", "{}", http.StatusBadRequest, compareBytes("unable to create database, db already exists")},
				{"/v1/db/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db/doc\"}")},
				{"/v1/db/doc2", "PUT", "{\"key\":\"value2\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db/doc2\"}")},
				{"/v1/db2", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db2\"}")},
				{"/v1/db2/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db2/doc\"}")},
				{"/v1/db2/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"key\":\"value\"}")},
				{"/v1/db2/", "GET", "", http.StatusOK, func(got []byte) error {
					var gotStructs []struct {
						Path string `json:"path"`
						Doc  string `json:"doc"`
						Meta any    `json:"meta"`
					}
					json.Unmarshal(got, &gotStructs)
					sort.Slice(gotStructs, func(i, j int) bool {
						return gotStructs[i].Path < gotStructs[j].Path
					})
					// t.Logf("%s", string(got))
					expectedPaths := []string{"doc"}
					expectedBodys := []string{"{\"key\":\"value\"}"}
					for i, gotStruct := range gotStructs {
						b, _ := json.Marshal(gotStruct)
						if err := compareDocs(expectedPaths[i], expectedBodys[i])(b); err != nil {
							return fmt.Errorf("Error in document %d: %s", i, err.Error())
						}
					}
					return nil
				}},
				{"/v1/db/", "GET", "", http.StatusOK, func(got []byte) error {
					var gotStructs []struct {
						Path string `json:"path"`
						Doc  string `json:"doc"`
						Meta any    `json:"meta"`
					}
					json.Unmarshal(got, &gotStructs)
					sort.Slice(gotStructs, func(i, j int) bool {
						return gotStructs[i].Path < gotStructs[j].Path
					})
					expectedPaths := []string{"doc", "doc2"}
					expectedBodys := []string{"{\"key\":\"value\"}", "{\"key\":\"value2\"}"}
					for i, gotStruct := range gotStructs {
						b, _ := json.Marshal(gotStruct)
						if err := compareDocs(expectedPaths[i], expectedBodys[i])(b); err != nil {
							return fmt.Errorf("Error in document %d: %s", i, err.Error())
						}
					}
					return nil
				}},
			},
		},
	}
	for i, ltt := range tests {
		t.Run(ltt.name, func(t *testing.T) {
			port := 8080 + i
			server := serve(port)
			defer server.Close()
			for j, tt := range ltt.commands {
				ans := testReq(port, tt.path, tt.method, tt.body, "", t)
				if ans.StatusCode != tt.expectedStatus {
					t.Errorf("STEP %d: STATUS CODE WRONG: got %s, want %d", j, ans.Status, tt.expectedStatus)
				}
				body, _ := io.ReadAll(ans.Body)
				if err := tt.bodyValidator(body); err != nil {
					t.Errorf("RETURN BODY WRONG: %s", err.Error())
				}
			}
		})
	}
}
