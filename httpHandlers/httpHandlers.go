// This package contains the httpHandlers for each path, as well as a router
// that sends requests to the correct handler
package httpHandlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/systemAccessor"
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

// The interface needed by anything that handles/sends server side events
type sseContext interface {
	http.ResponseWriter
	http.Flusher
	context.Context
}

// A type that satisfies the type bound needed to send a put document command
type putDoc struct {
	path      []string
	contents  json.RawMessage
	user      string
	timestamp int64
}

// Basic getter
func (p putDoc) GetTimestamp() int64 {
	return p.timestamp
}

// Basic getter
func (d putDoc) GetPath() []string {
	return d.path
}

// Basic getter
func (d putDoc) GetContents() json.RawMessage {
	return d.contents
}

// Basic getter
func (d putDoc) GetUser() string {
	return d.user
}

// The interface bound needed for an injected authenticator
type Authenticator interface {
	AddUser(user string) string
	CheckToken(token string) (string, bool)
	Delete(token string)
}

// An owlDBRouter has a serveHTTP method and routes each request to the correct handlers
type owlDBRouter struct {
	parser         PathParser                    // the router method needs a way to parse paths into tokens
	systemAccessor systemAccessor.SystemAccessor // provides safe concurrent access to the underlying data structures used for storage
	authToks       Authenticator                 // Need to guard request against an authenticator
}

// NewOwlDBRouter constructs an owlDBRouter with the injected dependencies
//   - parser accepts an interface that can parse a path string into a list of tokens
//   - sa is an interface that provides concurrent access to an underlying storage system
//   - a accepts an instance of an authenticator that allows one to Add, Delete, and Check users/tokens
func NewOwlDBRouter(parser PathParser, sa systemAccessor.SystemAccessor, a Authenticator) (oMux *owlDBRouter) {
	oMux = &owlDBRouter{parser, sa, a}
	return
}

func jsonMustMarshal(v any) []byte {
	val, err := json.Marshal(v)
	if err != nil {
		slog.Error("⚠️ FAILED A MUST MARSHAL, VERY VERY BAD ⚠️\n")
		return []byte{}
	}
	return val
}

// # Request Handlers

// handleAuth takes care of paths that start with /auth (authorization requests)
//   - POST generates a token for a user and adds them to the set of authenticated users (does not require authorization)
//   - DELETE deletes the token in the Authorization header and corresponding user
func (o owlDBRouter) handleAuth(w http.ResponseWriter, r *http.Request, path []string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodPost:

		// Read request body containing username
		contents, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			slog.Error("httpLogin: error reading username in request body")
			http.Error(w, `"failed to read username from POST request"`, http.StatusBadRequest)
			return
		}
		slog.Info("httpLogin: read POST login request", "username contents", contents)

		// Unmarshal request body and retrieve username
		var userData map[string]string
		err = json.Unmarshal(contents, &userData)
		if err != nil {
			slog.Error("httpLogin: error generating random token")
			http.Error(w, `"Bad request body"`, http.StatusBadRequest)
		}

		slog.Info("httpLogin: unmarshaled request body", "username contents", userData)

		var username string
		for _, value := range userData {
			username = value
			break
		}

		slog.Info("httpLogin: got username", "username", username)
		// generating random token and adding the token and username pair to the authenticator
		tok := o.authToks.AddUser(username)
		slog.Info("httpLogin: added token and username to map", "newToken", tok)

		tokenMap := map[string]string{"token": tok}
		jsonResp := jsonMustMarshal(tokenMap)

		slog.Info("httpLogin: marshaled into json", "response", jsonResp)
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(jsonResp)
	case http.MethodDelete:
		// At this point we have checked authorization so we know this header exists
		reqToken := r.Header.Get("Authorization")
		splitToken := strings.Split(reqToken, "Bearer ")
		reqToken = splitToken[1]
		o.authToks.Delete(reqToken)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleDatabase takes care of paths of the form /v1/<database>
//   - PUT creates a new database
//   - DELETE deletes an existing database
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
			w.Write(jsonMustMarshal(err.Error()))
			break
		}

		// If the database is created we build the response
		res := jsonMustMarshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path})

		// send headers and response
		w.Header().Add("Location", r.URL.Path)
		w.WriteHeader(http.StatusCreated)
		w.Write(res)
	// Skeleton for case delete
	case http.MethodDelete:
		// Ask the concurrent system accessor to create a database
		err := o.systemAccessor.DeleteDatabaseCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}
		// send header
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleDatabaseSlash takes care of paths of the form /v1/<database>/
//   - GET gets all documents in a database
//   - POST creates a new document in the database with the given body
func (o owlDBRouter) handleDatabaseSlash(w http.ResponseWriter, r *http.Request, path Path, user string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// A user can get or post on a database slash path
	switch r.Method {
	case http.MethodGet:
		mode := r.URL.Query().Get("mode")
		subscribe := (mode == "subscribe")
		var f http.Flusher
		if subscribe {
			// Set up event stream connection
			var ok bool
			f, ok = w.(http.Flusher)
			if !ok {
				slog.Warn("streaming unsupported")
				return
			}
		}

		intervalStr := r.URL.Query().Get("interval")
		if intervalStr == "" {
			intervalStr = "[,]"
		}
		intervalMatcher := regexp.MustCompile(`\[([^,]*),([^\]]*)\]`)
		matches := intervalMatcher.FindSubmatch([]byte(intervalStr))
		if len(matches) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			errStr, _ := json.Marshal("Bad Interval")
			w.Write(errStr)
			break
		}
		interval := systemAccessor.Interval{L: string(matches[1]), R: string(matches[2])}

		c := &struct {
			http.ResponseWriter
			http.Flusher
			context.Context
		}{w, f, r.Context()}
		if subscribe {
			subscribeHeaders(c)
		}
		// Get corresponds to getting all documents in a database
		docs, err := o.systemAccessor.GetDatabaseCommand(path, subscribe, c, interval)
		if subscribe {
			keepSubscriptionAlive(c)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}

		// If the get is successful we build the response
		rets := make([]struct {
			Path string            `json:"path"`
			Doc  json.RawMessage   `json:"doc"`
			Meta document.Metadata `json:"meta"`
		}, 0)

		for _, d := range docs {
			rets = append(rets, struct {
				Path string            `json:"path"`
				Doc  json.RawMessage   `json:"doc"`
				Meta document.Metadata `json:"meta"`
			}{d.GetRelativePath(), d.GetContents(), d.GetMeta()})
		}

		ret := jsonMustMarshal(rets)

		// send headers and response
		w.WriteHeader(http.StatusOK)
		w.Write(ret)
	// Skeleton for case post
	case http.MethodPost:
		// This command requires us to get more than the request path
		body, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write(jsonMustMarshal(err.Error()))
			return
		}
		// ask the concurrent system accessor to create/replace our document
		name, err := o.systemAccessor.PostDatabaseCommand(putDoc{path: path, contents: body, user: user})
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}

		// if the creation/replacement succeeded, build the response
		ret := jsonMustMarshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path + name})

		// send the response (setting the correct headers)
		w.WriteHeader(http.StatusCreated)
		w.Header().Add("Location", r.URL.Path+name)
		w.Write(ret)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleCollectionSlash takes care of paths of the form /v1/<database>/<collection-path>/
//   - GET gets all documents in a collection
//   - POST creates a new document in the collection with the given body
//   - PUT creates a new collection at the path
//   - DELETE deletes an existing collection
func (o owlDBRouter) handleCollectionSlash(w http.ResponseWriter, r *http.Request, path Path, user string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		mode := r.URL.Query().Get("mode")
		subscribe := (mode == "subscribe")
		var f http.Flusher
		if subscribe {
			// Set up event stream connection
			var ok bool
			f, ok = w.(http.Flusher)
			if !ok {
				slog.Warn("streaming unsupported")
				return
			}
		}

		intervalStr := r.URL.Query().Get("interval")
		if intervalStr == "" {
			intervalStr = "[,]"
		}
		intervalMatcher := regexp.MustCompile(`\[([^,]*),([^\]]*)\]`)
		matches := intervalMatcher.FindSubmatch([]byte(intervalStr))
		if len(matches) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write(jsonMustMarshal("Bad Interval"))
			break
		}
		interval := systemAccessor.Interval{L: string(matches[1]), R: string(matches[2])}

		c := &struct {
			http.ResponseWriter
			http.Flusher
			context.Context
		}{w, f, r.Context()}
		if subscribe {
			subscribeHeaders(c)
		}
		// Get corresponds to getting all documents in a database
		docs, err := o.systemAccessor.GetCollectionCommand(path, subscribe, c, interval)
		if subscribe {
			keepSubscriptionAlive(c)
		}
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}

		// If the get is successful we build the response
		rets := make([]struct {
			Path string            `json:"path"`
			Doc  json.RawMessage   `json:"doc"`
			Meta document.Metadata `json:"meta"`
		}, 0)

		for _, d := range docs {
			rets = append(rets, struct {
				Path string            `json:"path"`
				Doc  json.RawMessage   `json:"doc"`
				Meta document.Metadata `json:"meta"`
			}{d.GetRelativePath(), d.GetContents(), d.GetMeta()})
		}

		ret := jsonMustMarshal(rets)

		// send headers and response
		w.WriteHeader(http.StatusOK)
		w.Write(ret)
	case http.MethodPost:
		// This command requires us to get more than the request path
		body, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write(jsonMustMarshal(err.Error()))
			return
		}
		// ask the concurrent system accessor to create/replace our document
		name, err := o.systemAccessor.PostCollectionCommand(putDoc{path: path, contents: body, user: user})
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}

		// if the creation/replacement succeeded, build the response
		ret, err := json.Marshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path + name})
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			break
		}
		// send the response (setting the correct headers)
		w.WriteHeader(http.StatusCreated)
		w.Header().Add("Location", r.URL.Path+name)
		w.Write(ret)
	case http.MethodPut:
		// Ask the concurrent system accessor to create a database
		err := o.systemAccessor.CreateCollectionCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}

		// If the database is created we build the response
		res := jsonMustMarshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path[:len(r.URL.Path)-1]})

		// send headers and response
		w.Header().Add("Location", r.URL.Path[:len(r.URL.Path)-1])
		w.WriteHeader(http.StatusCreated)
		w.Write(res)
	case http.MethodDelete:
		// Ask the concurrent system accessor to create a database
		err := o.systemAccessor.DeleteCollectionCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}
		// send header
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleDocument takes care of paths of the form /v1/<database>/<document-path>
//   - GET gets a document at the uri
//   - PUT creates or replaces a document at the uri (can be made conditional on lastUpdatedAt timestamp)
//   - PATCH applies a set of update operations atomically to a document
//   - DELETE deletes an existing document
func (o owlDBRouter) handleDocument(w http.ResponseWriter, r *http.Request, path Path, user string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// A user can get, put, delete, or patch on a document path
	switch r.Method {
	// Get corresponds to getting a document
	case http.MethodGet:
		// Ask the concurrent system accessor to get said document
		mode := r.URL.Query().Get("mode")
		subscribe := (mode == "subscribe")
		var f http.Flusher
		if subscribe {
			// Set up event stream connection
			var ok bool
			f, ok = w.(http.Flusher)
			if !ok {
				slog.Warn("streaming unsupported")
				return
			}
		}

		c := &struct {
			http.ResponseWriter
			http.Flusher
			context.Context
		}{w, f, r.Context()}
		if subscribe {
			subscribeHeaders(c)
		}
		doc, err := o.systemAccessor.GetDocumentCommand(path, subscribe, c)

		if subscribe {
			keepSubscriptionAlive(c)
		}
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}
		// if the get succeeded we build the response
		ret := jsonMustMarshal(struct {
			Path string            `json:"path"`
			Doc  json.RawMessage   `json:"doc"`
			Meta document.Metadata `json:"meta"`
		}{doc.GetRelativePath(), doc.GetContents(), doc.GetMeta()})

		// Send the response
		w.WriteHeader(http.StatusOK)
		w.Write(ret)
	// Put corresponds to creating or replacing a document at a specified path
	case http.MethodPut:
		// This command requires us to get more than the request path
		body, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write(jsonMustMarshal(err.Error()))
			return
		}

		timestampstr := r.URL.Query().Get("timestamp")
		timestampint, err := strconv.ParseInt(timestampstr, 10, 64)
		var timestamp int64
		if err == nil {
			timestamp = timestampint
		} else {
			timestamp = 0
		}

		// ask the concurrent system accessor to create/replace our document
		previouslyThere, err := o.systemAccessor.PutDocumentCommand(putDoc{path: path, contents: body, user: user, timestamp: timestamp})
		if err != nil {
			slog.Warn(err.Error())
			if previouslyThere {
				w.WriteHeader(http.StatusBadRequest)
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
			w.Write(jsonMustMarshal(fmt.Sprintf("unable to create/replace document: %s", err.Error())))
			break
		}

		// if the creation/replacement succeeded, build the response
		ret := jsonMustMarshal(struct {
			Uri string `json:"uri"`
		}{Uri: r.URL.Path})

		// send the response (setting the correct headers)
		if previouslyThere {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusCreated)
		}
		w.Header().Add("Location", r.URL.Path)
		w.Write(ret)
	case http.MethodDelete:
		// Ask the concurrent system accessor to create a database
		err := o.systemAccessor.DeleteDocumentCommand(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}
		// send header
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPatch:
		body, err := io.ReadAll(r.Body)
		defer r.Body.Close()
		if err != nil {
			slog.Warn(err.Error())
			w.WriteHeader(http.StatusBadRequest)
			w.Write(jsonMustMarshal(err.Error()))
			return
		}
		var unmarsheldBody []patch
		err = json.Unmarshal(body, &unmarsheldBody)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write(jsonMustMarshal("Malformed Request"))
			break
		}
		var commands patches
		for _, c := range unmarsheldBody {
			commands = append(commands, c)
		}
		attempted, err := o.systemAccessor.PatchDocumentCommand(PatchCommand{path, commands, user})
		if !attempted && err != nil {
			w.WriteHeader(http.StatusNotFound)
			w.Write(jsonMustMarshal(err.Error()))
			break
		}
		w.WriteHeader(http.StatusOK)

		var message string
		if err != nil {
			message = err.Error()
		} else {
			message = "Patches Applied"
		}

		ret := jsonMustMarshal(struct {
			Uri         string `json:"uri"`
			PatchFailed bool   `json:"patchFailed"`
			Message     string `json:"message"`
		}{Uri: r.URL.Path, PatchFailed: err != nil, Message: message})

		// send the response (setting the correct headers)
		w.Header().Add("Location", r.URL.Path)
		w.Write(ret)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// ServeHTTP checks authentication and then switches on paths to call the correct handler,
// handlers themselves switch on request method
func (o *owlDBRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slog.Info("Handling Request", "Host", r.Host, "URL", r.URL.Path, "Method", r.Method)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Immediately send back options if requested, this isn't different per path
	if r.Method == http.MethodOptions {
		options(w, r)
		return
	}

	// Anything else requires the path to be parsed into tokens
	path, err := o.parser.ParsePath(r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(jsonMustMarshal(err.Error()))
		return
	}
	pathLen := len(path)

	// the only valid path with one token is an auth request
	// and said auth request is only valid before auth check if it is a post
	if path[0] == "auth" && pathLen == 1 && r.Method == "POST" {
		o.handleAuth(w, r, path)
		return
	}

	// beyond this point all methods are protected by an authorization check
	reqToken := r.Header.Get("Authorization")
	if reqToken == "" {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write(jsonMustMarshal("Unauthorized"))
		return
	}
	splitToken := strings.Split(reqToken, "Bearer ")
	if len(splitToken) != 2 {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write(jsonMustMarshal("Unauthorized"))
		return
	}
	reqToken = splitToken[1]
	user, ok := o.authToks.CheckToken(reqToken)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write(jsonMustMarshal("Unauthorized"))
		return
	}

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
		o.handleDatabaseSlash(w, r, path[:pathLen-1], user)
		return
	}

	// this form is a collection with a slash at the end
	if path[pathLen-1] == "" {
		o.handleCollectionSlash(w, r, path[:pathLen-1], user)
		return
	}

	// anything else is a document (documents don't end with "/", collections do)
	o.handleDocument(w, r, path, user)

}

// A standard slate of options we can send to anyone who asks
func options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Last-Event-ID")

	w.WriteHeader(http.StatusOK)
}

// A standard slate of headers that must preflight server side events
func subscribeHeaders(c sseContext) {
	c.Header().Set("Content-Type", "text/event-stream")
	c.Header().Set("Cache-Control", "no-cache")
	c.Header().Set("Connection", "keep-alive")
	c.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Last-Event-ID")
	c.Header().Set("Access-Control-Allow-Origin", "*")
	c.WriteHeader(http.StatusOK)
	c.Flush()
}

// a standard function to keep a handler from returning and invalidating its
// readers and writers until the keep-alive connection is killed
func keepSubscriptionAlive(c sseContext) {
	for {
		select {
		case <-c.Done():
			// Client closed connection
			slog.Info("Client closed connection")
			return
		case <-time.After(10 * time.Second):
			// Send keep alive comment to prevent the client from closing the connection from inactivity
			c.Write([]byte(": Keep Alive comment"))
			c.Flush()
		}
	}
}
