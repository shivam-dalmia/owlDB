package httpHandlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
)

type Path []string

func (p Path) GetPath() []string {
	return p
}

type PathParser interface {
	ParsePath(pathname string) ([]string, error)
}

type owlDBMux struct {
	parser         PathParser
	systemAccessor ISystemAccessor.SystemAccessor
}

func MakeOwlDBMux(parser PathParser, sa ISystemAccessor.SystemAccessor) (oMux http.Handler) {
	oMux = &owlDBMux{parser, sa}
	return
}

func (o owlDBMux) handleAuth(w http.ResponseWriter, r *http.Request, path []string) {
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

func (o owlDBMux) handleDatabase(w http.ResponseWriter, r *http.Request, path Path) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodPut:
		err := o.systemAccessor.CreateDatabaseCommand(path)

		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(err.Error()))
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

func (o owlDBMux) handleDatabaseSlash(w http.ResponseWriter, r *http.Request, path Path) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		docs, err := o.systemAccessor.GetDatabaseCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(err.Error()))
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

func (o owlDBMux) handleCollectionSlash(w http.ResponseWriter, r *http.Request, path []string) {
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

func (o owlDBMux) handleDocument(w http.ResponseWriter, r *http.Request, path Path) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		doc, err := o.systemAccessor.GetDocumentCommand(path)
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(err.Error()))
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
			w.Write([]byte(err.Error()))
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
			w.Write([]byte(err.Error()))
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

func (o *owlDBMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slog.Info("Handling Request", "Host", r.Host, "URL", r.URL, "Method", r.Method)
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

	if l == 3 && path[2] == "" { // this form is a database with a slash
		o.handleDatabaseSlash(w, r, path)
		return
	}

	if path[l-1] == "" { // this form is a collection with a slash
		o.handleCollectionSlash(w, r, path)
		return
	}

	// anything else is a document (documents don't end with "/" collections do)
	o.handleDocument(w, r, path)

}

func options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}
