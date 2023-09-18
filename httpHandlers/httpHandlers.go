package httpHandlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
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

// An owlDBRouter has a serveHTTP method and routes each request to the correct handlers
type owlDBRouter struct {
	parser         PathParser
	systemAccessor ISystemAccessor.SystemAccessor
}

// NewOwlDBRouter constructs an owlDBRouter with the injected dependencies
// - parser accepts an interface that can parse a path string into a list of tokens
// - sa is an interface that provides concurrent access to an underlying storage system
func NewOwlDBRouter(parser PathParser, sa ISystemAccessor.SystemAccessor) (oMux *owlDBRouter) {
	oMux = &owlDBRouter{parser, sa}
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

	switch r.Method {
	case http.MethodPut:
		err := o.systemAccessor.CreateDatabaseCommand(path)

		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}
		ret, err := json.Marshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path})
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)
			break
		}
		w.Header().Add("Location", r.URL.Path)
		w.WriteHeader(http.StatusCreated)
		w.Write(ret)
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

	switch r.Method {
	case http.MethodGet:
		docs, err := o.systemAccessor.GetDatabaseCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}
		rets := make([]struct {
			Path string `json:"path"`
			Doc  string `json:"doc"`
			Meta IDocument.Metadata
		}, 0)

		for _, d := range docs {
			rets = append(rets, struct {
				Path string `json:"path"`
				Doc  string `json:"doc"`
				Meta IDocument.Metadata
			}{d.GetRelativePath(), string(d.GetContents()), d.GetMeta()})
		}

		ret, err := json.Marshal(rets)
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)
			break
		}
		w.WriteHeader(http.StatusOK)
		w.Write(ret)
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

	switch r.Method {
	case http.MethodGet:
		doc, err := o.systemAccessor.GetDocumentCommand(path)
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(http.StatusNotFound)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}

		ret, err := json.Marshal(struct {
			Path string `json:"path"`
			Doc  string `json:"doc"`
			Meta IDocument.Metadata
		}{doc.GetRelativePath(), string(doc.GetContents()), doc.GetMeta()})
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)

			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}
		w.WriteHeader(http.StatusOK)
		w.Write(ret)
	case http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		replaced, err := o.systemAccessor.PutDocumentCommand(putDoc{path: path, contents: body, user: "test user"})
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			errStr, _ := json.Marshal(err.Error())
			w.Write(errStr)
			break
		}
		ret, err := json.Marshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path})
		if err != nil {
			slog.Error("This should not have happened")
			w.WriteHeader(http.StatusBadRequest)
			break
		}
		if replaced {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusCreated)
		}
		w.Write(ret)
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)
	case http.MethodPatch:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// ServeHTTP switches on paths to call the correct handler,
// handlers themselves switch on request method
func (o *owlDBRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slog.Info("Handling Request", "Host", r.Host, "URL", r.URL, "Method", r.Method)

	// Immediately send back options
	if r.Method == http.MethodOptions {
		options(w, r)
		return
	}

	path, err := o.parser.ParsePath(r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	l := len(path)

	if path[0] == "auth" && l == 1 { // auth request
		o.handleAuth(w, r, path)
		return
	}
	if path[0] != "v1" { //any other type of request must be versioned
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if l == 2 { // if there is just one thing after the v1 its a database
		o.handleDatabase(w, r, path)
		return
	}

	if l%2 == 0 { // all other valid reqs have an odd number of tokens
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if l == 3 && path[2] == "" { // this form is a database with a slash at the end
		o.handleDatabaseSlash(w, r, path)
		return
	}

	if path[l-1] == "" { // this form is a collection with a slash at the end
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
