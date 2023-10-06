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

func serve(skipList *skiplist.SkipList[string, owlDB.Database], schema *jsonSchema.SchemaValidator, port int) (server http.Server) {
	server.Handler = httpHandlers.NewOwlDBRouter(PathParserFunc(pathparsing.ParsePath), systemAccessor.NewDatabaseSystemAccessor(owlDB.NewSystem(skipList, schema, DocumentFactoryFunc(MakeDocument))))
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

		if expectedBody != gotStruct.Doc {
			return fmt.Errorf("Body wrong got %s wanted %s", gotStruct.Doc, expectedBody)
		}
		if expectedPath != gotStruct.Path {
			return fmt.Errorf("Path wrong got %s wanted %s", gotStruct.Path, expectedPath)
		}
		return nil
	}
}

func compareDocsList(expectedPaths []string, expectedBodys []string) func([]byte) error {
	return func(got []byte) error {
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
		for i, gotStruct := range gotStructs {
			b, _ := json.Marshal(gotStruct)
			if err := compareDocs(expectedPaths[i], expectedBodys[i])(b); err != nil {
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
				{"/v1/database", "PUT", "{}}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/database\"}")},
			},
		},
		{name: "Add a document",
			commands: []testCommand{
				{"/v1/db1", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db1\"}")},
				{"/v1/db1/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db1/doc\"}")},
			},
		},
		{name: "Add and get a document",
			commands: []testCommand{
				{"/v1/db2", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db2\"}")},
				{"/v1/db2/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db2/doc\"}")},
				{"/v1/db2/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"key\":\"value\"}")},
			},
		},
		{name: "Add and get documents",
			commands: []testCommand{
				{"/v1/db3", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db3\"}")},
				{"/v1/db3/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db3/doc\"}")},
				{"/v1/db3/doc2", "PUT", "{\"key\":\"value2\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db3/doc2\"}")},
				{"/v1/db3/", "GET", "", http.StatusOK, compareDocsList([]string{"doc", "doc2"}, []string{"{\"key\":\"value\"}", "{\"key\":\"value2\"}"})},
			},
		},
		{name: "Get a non existent document",
			commands: []testCommand{
				{"/v1/db4", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db4\"}")},
				{"/v1/db4/doc", "GET", "", http.StatusNotFound, compareBytes("\"document does not exist\"")},
			},
		},
		{name: "Get a non existent document from a non existent database",
			commands: []testCommand{
				{"/v1/db5/doc", "GET", "", http.StatusNotFound, compareBytes("\"database does not exist\"")},
			},
		},
		{name: "Get non existent documents from a non existent database",
			commands: []testCommand{
				{"/v1/db6/", "GET", "", http.StatusNotFound, compareBytes("\"database does not exist\"")},
			},
		},
		{name: "Put document into a non existent database",
			commands: []testCommand{
				{"/v1/db7/doc", "PUT", "", http.StatusBadRequest, compareBytes("\"database does not exist\"")},
			},
		},
		{name: "Document creation and replacement give different codes",
			commands: []testCommand{
				{"/v1/db8", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db8\"}")},
				{"/v1/db8/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db8/doc\"}")},
				{"/v1/db8/doc", "PUT", "{\"key\":\"value2\"}", http.StatusOK, compareBytes("{\"uri\":\"/v1/db8/doc\"}")},
			},
		},
		{name: "Add and get documents in multiple databases",
			commands: []testCommand{
				{"/v1/db9", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db9\"}")},
				{"/v1/db9", "PUT", "{}", http.StatusBadRequest, compareBytes("\"unable to create database, db9 already exists\"")},
				{"/v1/db9/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db9/doc\"}")},
				{"/v1/db9/doc2", "PUT", "{\"key\":\"value2\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db9/doc2\"}")},
				{"/v1/db10", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db10\"}")},
				{"/v1/db10/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db10/doc\"}")},
				{"/v1/db10/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"key\":\"value\"}")},
				{"/v1/db10/", "GET", "", http.StatusOK, compareDocsList([]string{"doc"}, []string{"{\"key\":\"value\"}"})},
				{"/v1/db9/", "GET", "", http.StatusOK, compareDocsList([]string{"doc", "doc2"}, []string{"{\"key\":\"value\"}", "{\"key\":\"value2\"}"})},
			},
		},
		{name: "Patch a document with ObjectAdd",
			commands: []testCommand{
				{"/v1/db11", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db11\"}")},
				{"/v1/db11/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db11/doc\"}")},
				{"/v1/db11/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db11/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db11/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"a\":1,\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document with ArrayAdd",
			commands: []testCommand{
				{"/v1/db15", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db15\"}")},
				{"/v1/db15/doc", "PUT", "{\"a\":[]}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db15/doc\"}")},
				{"/v1/db15/doc", "PATCH", "[{\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db15/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db15/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"a\":[1]}")},
			},
		},
		{name: "Patch a document with ArrayRemove",
			commands: []testCommand{
				{"/v1/db16", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db16\"}")},
				{"/v1/db16/doc", "PUT", "{\"a\":[1]}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db16/doc\"}")},
				{"/v1/db16/doc", "PATCH", "[{\"op\": \"ArrayRemove\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db16/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db16/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"a\":[]}")},
			},
		},
		{name: "Patch a document with ArrayRemove failure",
			commands: []testCommand{
				{"/v1/db17", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db17\"}")},
				{"/v1/db17/doc", "PUT", "{\"a\":\"[1]\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db17/doc\"}")},
				{"/v1/db17/doc", "PATCH", "[{\"op\": \"ArrayRemove\",\"path\": \"/a\",\"value\": 1}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db17/doc\",\"patchFailed\":true,\"message\":\"string is not a collection\"}")},
			},
		},
		{name: "Patch a document with many ObjectAdds",
			commands: []testCommand{
				{"/v1/db12", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db12\"}")},
				{"/v1/db12/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db12/doc\"}")},
				{"/v1/db12/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}, {\"op\": \"ObjectAdd\",\"path\": \"/b\",\"value\": 2}, {\"op\": \"ObjectAdd\",\"path\": \"/c\",\"value\": {\"obj\":1}}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db12/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db12/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/c/new\",\"value\": \"new\"}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db12/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db12/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"a\":1,\"b\":2,\"c\":{\"new\":\"new\",\"obj\":1},\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document with ObjectAdd and ArrayAdd",
			commands: []testCommand{
				{"/v1/db18", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db18\"}")},
				{"/v1/db18/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db18/doc\"}")},
				{"/v1/db18/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": []}, {\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": 2}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db18/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db18/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"a\":[2],\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document with ArrayAdd and ObjectAdd",
			commands: []testCommand{
				{"/v1/db19", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db19\"}")},
				{"/v1/db19/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db19/doc\"}")},
				{"/v1/db19/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": []}, {\"op\": \"ArrayAdd\",\"path\": \"/a\",\"value\": {}}, {\"op\": \"ObjectAdd\",\"path\": \"/a/0/b\",\"value\": 1}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db19/doc\",\"patchFailed\":false,\"message\":\"Patches Applied\"}")},
				{"/v1/db19/doc", "GET", "", http.StatusOK, compareDocs("doc", "{\"a\":[{\"b\":1}],\"key\":\"value\"}")},
			},
		},
		{name: "Patch a document malformed request",
			commands: []testCommand{
				{"/v1/db13", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db13\"}")},
				{"/v1/db13/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db13/doc\"}")},
				{"/v1/db13/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": }]", http.StatusBadRequest, compareBytes("\"Malformed Request\"")},
			},
		},
		{name: "Patch a document bad json pointer",
			commands: []testCommand{
				{"/v1/db14", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db14\"}")},
				{"/v1/db14/doc", "PUT", "{\"key\":\"value\"}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db14/doc\"}")},
				{"/v1/db14/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a/b\",\"value\": 1}]", http.StatusOK, compareBytes("{\"uri\":\"/v1/db14/doc\",\"patchFailed\":true,\"message\":\"key a not in map\"}")},
			},
		},
		{name: "Patch a document that dosen't exist",
			commands: []testCommand{
				{"/v1/db20", "PUT", "{}", http.StatusCreated, compareBytes("{\"uri\":\"/v1/db20\"}")},
				{"/v1/db20/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusNotFound, compareBytes("\"document does not exist\"")},
			},
		},
		{name: "Patch a document in a nonexistent database",
			commands: []testCommand{
				{"/v1/db21/doc", "PATCH", "[{\"op\": \"ObjectAdd\",\"path\": \"/a\",\"value\": 1}]", http.StatusNotFound, compareBytes("\"database does not exist\"")},
			},
		},
	}
	port := 8080
	schemaFileName := "./schemaEmpty.json"
	schema, _ := jsonSchema.NewSchema(schemaFileName)
	skipList := skiplist.New[string, owlDB.Database]()
	server := serve(skipList, schema, port)
	defer server.Close()

	for _, ltt := range tests {
		t.Run(ltt.name, func(t *testing.T) {
			local_commands := ltt.commands
			t.Parallel()
			for j, tt := range local_commands {
				ans := testReq(port, tt.path, tt.method, tt.body, "", t)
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
