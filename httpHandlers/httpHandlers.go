// This package contains the httpHandlers for each path, as well as a router
// that sends requests to the correct handler
package httpHandlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonSchema"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// # Types

// Path type satisfies the interface of anything that needs a path
type Path []string

func (p Path) GetPath() []string {
	return p
}

// Interface for dependency injection of the path parser
type PathParser interface {
	ParsePath(pathname string) ([]string, error)
}

// A type that satisfies the type bound needed to send a put document command
type putDoc struct {
	path     []string
	contents json.RawMessage
	user     string
}

func (d putDoc) GetPath() []string {
	return d.path
}
func (d putDoc) GetContents() json.RawMessage {
	return d.contents
}
func (d putDoc) GetUser() string {
	return d.user
}

type patch struct {
	Op          ISystemAccessor.PATCHoperations `json:"op"`
	JsonPointer string                          `json:"path"`
	Value       json.RawMessage                 `json:"value"`
}

func (p patch) GetOp() ISystemAccessor.PATCHoperations {
	return p.Op
}
func (p patch) GetJsonPointer() string {
	return p.JsonPointer
}
func (p patch) GetValue() json.RawMessage {
	return p.Value
}

type patches []ISystemAccessor.PatchCommand

func (p patches) GetPatchCommands() []ISystemAccessor.PatchCommand {
	return p
}

type PatchCommand struct {
	ISystemAccessor.GetPather
	patches
}

// An owlDBRouter has a serveHTTP method and routes each request to the correct handlers
type owlDBRouter struct {
	schema         *jsonschema.Schema             // contains the compiled schema passed in as a CLI
	parser         PathParser                     // the router method needs a way to parse paths into tokens
	systemAccessor ISystemAccessor.SystemAccessor // provides safe concurrent access to the underlying data structures used for storage
}

// NewOwlDBRouter constructs an owlDBRouter with the injected dependencies
// - parser accepts an interface that can parse a path string into a list of tokens
// - sa is an interface that provides concurrent access to an underlying storage system
func NewOwlDBRouter(schema *jsonschema.Schema, parser PathParser, sa ISystemAccessor.SystemAccessor) (oMux *owlDBRouter) {
	oMux = &owlDBRouter{schema, parser, sa}
	return
}

// # Request Handlers

// handleAuth takes care of paths that start with /auth (authorization requests)
func (o owlDBRouter) handleAuth(w http.ResponseWriter, r *http.Request, path []string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodPost:
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleDatabase takes care of paths of the form /v1/<database>
func (o owlDBRouter) handleDatabase(w http.ResponseWriter, r *http.Request, path Path) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// A user can put or delete on a database path
	switch r.Method {
	// Put corresponds to creating a database
	case http.MethodPut:
		// Ask the concurrent system accessor to create a database
		err := o.systemAccessor.CreateDatabaseCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}

		// If the database is created we build the response
		res, err := json.Marshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path})
		if err != nil {
			slog.Error("JSON Failed to marshal, this should never happen")
			w.WriteHeader(http.StatusBadRequest)
			break
		}

		// send headers and response
		w.Header().Add("Location", r.URL.Path)
		w.WriteHeader(http.StatusCreated)
		w.Write(res)
	// Skeleton for case delete
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleDatabaseSlash takes care of paths of the form /v1/<database>/
func (o owlDBRouter) handleDatabaseSlash(w http.ResponseWriter, r *http.Request, path Path) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// A user can get or post on a database slash path
	switch r.Method {
	case http.MethodGet:
		// Get corresponds to getting all documents in a database
		docs, err := o.systemAccessor.GetDatabaseCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}

		// If the get is successful we build the response
		rets := make([]struct {
			Path string             `json:"path"`
			Doc  string             `json:"doc"`
			Meta IDocument.Metadata `json:"meta"`
		}, 0)

		for _, d := range docs {
			rets = append(rets, struct {
				Path string             `json:"path"`
				Doc  string             `json:"doc"`
				Meta IDocument.Metadata `json:"meta"`
			}{d.GetRelativePath(), string(d.GetContents()), d.GetMeta()})
		}

		ret, err := json.Marshal(rets)
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)
			break
		}

		// send headers and response
		w.WriteHeader(http.StatusOK)
		w.Write(ret)
	// Skeleton for case post
	case http.MethodPost:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleCollectionSlash takes care of paths of the form /v1/<database>/<collection-path>/
func (o owlDBRouter) handleCollectionSlash(w http.ResponseWriter, r *http.Request, path []string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		w.WriteHeader(http.StatusOK)
	case http.MethodPost:
		w.WriteHeader(http.StatusOK)
	case http.MethodPut:
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleDocument takes care of paths of the form /v1/<database>/<document-path>
func (o owlDBRouter) handleDocument(w http.ResponseWriter, r *http.Request, path Path) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// A user can get, put, delete, or patch on a document path
	switch r.Method {
	// Get corresponds to getting a document
	case http.MethodGet:
		// Ask the concurrent system accessor to get said document
		doc, err := o.systemAccessor.GetDocumentCommand(path)
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(http.StatusNotFound)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}

		// if the get succeeded we build the response
		ret, err := json.Marshal(struct {
			Path string             `json:"path"`
			Doc  string             `json:"doc"`
			Meta IDocument.Metadata `json:"meta"`
		}{doc.GetRelativePath(), string(doc.GetContents()), doc.GetMeta()})
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)

			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}
		// Send the response
		w.WriteHeader(http.StatusOK)
		w.Write(ret)
	// Put corresponds to creating or replacing a document at a specified path
	case http.MethodPut:
		// This command requires us to get more than the request path
		body, _ := io.ReadAll(r.Body)

		// Validate document contents against JSON schema
		valid, err := jsonSchema.ValidateDocument(o.schema, body)
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}
		if !valid {
			slog.Error("Document does not confrom to the JSON schema")
			w.WriteHeader(http.StatusBadRequest)
			break
		}

		// ask the concurrent system accessor to create/replace our document
		replaced, err := o.systemAccessor.PutDocumentCommand(putDoc{path: path, contents: body, user: "test user"})
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}

		// if the creation/replacement succeeded, build the response
		ret, err := json.Marshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path})
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)
			break
		}
		// send the response (setting the correct headers)
		if replaced {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusCreated)
		}
		w.Header().Add("Location", r.URL.Path)
		w.Write(ret)
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)
	case http.MethodPatch:
		body, _ := io.ReadAll(r.Body)
		var unmarsheldBody []patch
		err := json.Unmarshal(body, &unmarsheldBody)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			errStr, _ := json.Marshal("Malformed Request")
			w.Write(errStr)
			break
		}
		var commands patches
		for _, c := range unmarsheldBody {
			commands = append(commands, c)
		}
		attempted, err := o.systemAccessor.PatchDocumentCommand(PatchCommand{path, commands})
		if !attempted && err != nil {
			w.WriteHeader(http.StatusNotFound)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}
		w.WriteHeader(http.StatusOK)

		var message string
		if err != nil {
			message = err.Error()
		} else {
			message = "Patches Applied"
		}

		ret, err := json.Marshal(struct {
			Uri         string `json:"uri"`
			PatchFailed bool   `json:"patchFailed"`
			Message     string `json:"message"`
		}{Uri: r.URL.Path, PatchFailed: err != nil, Message: message})
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)
			break
		}
		// send the response (setting the correct headers)
		w.Header().Add("Location", r.URL.Path)
		w.Write(ret)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// ServeHTTP switches on paths to call the correct handler,
// handlers themselves switch on request method
func (o *owlDBRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slog.Info("Handling Request", "Host", r.Host, "URL", r.URL, "Method", r.Method)

	// Immediately send back options, this isn't different per path
	if r.Method == http.MethodOptions {
		options(w, r)
		return
	}

	// Anything else requires the path to be parsed into tokens
	path, err := o.parser.ParsePath(r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	pathLen := len(path)

	// the only valid path with one token is an auth request
	if path[0] == "auth" && pathLen == 1 {
		o.handleAuth(w, r, path)
		return
	}

	// any other type of request must be versioned, if it is not abort
	if path[0] != "v1" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// if there is just one thing after the v1 its a database path
	if pathLen == 2 {
		o.handleDatabase(w, r, path)
		return
	}

	// all other valid reqs have an odd number of tokens (either a database/collection slash (even + 1) or a document (odd))
	// so at this point if the path length is even we abort
	if pathLen%2 == 0 {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// this form is a database with a slash at the end
	if pathLen == 3 && path[2] == "" {
		o.handleDatabaseSlash(w, r, path)
		return
	}

	// this form is a collection with a slash at the end
	if path[pathLen-1] == "" {
		o.handleCollectionSlash(w, r, path)
		return
	}

	// anything else is a document (documents don't end with "/", collections do)
	o.handleDocument(w, r, path)

}

// A standard slate of options we can send to anyone who asks
func options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}
