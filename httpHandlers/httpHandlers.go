package httpHandlers

import (
	"net/http"
)

type PathParser interface {
	ParsePath(pathname string) ([]string, error)
}

func options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

type database struct{}

func (d database) handleAuth(w http.ResponseWriter, r *http.Request, path []string) {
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

func (d database) handleDatabase(w http.ResponseWriter, r *http.Request, path []string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodPut:
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (d database) handleDatabaseSlash(w http.ResponseWriter, r *http.Request, path []string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		w.WriteHeader(http.StatusOK)
	case http.MethodPost:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (d database) handleCollectionSlash(w http.ResponseWriter, r *http.Request, path []string) {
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

func (d database) handleDocument(w http.ResponseWriter, r *http.Request, path []string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		w.WriteHeader(http.StatusOK)
	case http.MethodPut:
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)
	case http.MethodPatch:
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

type owlDBMux struct {
	parser PathParser
	d      database
}

func (o *owlDBMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// slog.Info("Handle", "Host", r.Host, "URL", r.URL, "Meth", r.Method, "Headers", r.Header)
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
		o.d.handleAuth(w, r, path)
		return
	}
	if path[0] != "v1" { //any other type of request must be versioned
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if l == 2 { // if there is just one thing after the v1 its a database
		o.d.handleDatabase(w, r, path)
		return
	}

	if l%2 == 0 { // all other valid reqs have an odd number of tokens
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if l == 3 && path[2] == "" { // this form is a database with a slash
		o.d.handleDatabaseSlash(w, r, path)
		return
	}

	if path[l-1] == "" { // this form is a collection with a slash
		o.d.handleCollectionSlash(w, r, path)
		return
	}

	// anything else is a document (documents don't end with "/" collections do)
	o.d.handleDocument(w, r, path)

}

func MakeOwlDBMux(parser PathParser) (oMux http.Handler) {
	oMux = &owlDBMux{parser, database{}}
	return
}
