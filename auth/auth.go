package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type Authenticator struct {
	tokensToUsers map[*token]string
}

type token struct {
	tokenVal  string
	createdAt int64
}

func New() Authenticator {
	return Authenticator{map[*token]string{}}
}

func Options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

func (authenticator *Authenticator) HandleAuth(w http.ResponseWriter, r *http.Request) {
	slog.Info("HandleAuth: in HandleAuth!")

	if r.Method == http.MethodOptions {
		Options(w, r)
		return
	}

	switch r.Method {
	case http.MethodPost:
		authenticator.httpLogin(w, r)
		
	case http.MethodOptions:

	}
	slog.Info("HandleAuth: finished handling!")
}

func (authenticator *Authenticator) httpLogin(w http.ResponseWriter, r *http.Request) {
	slog.Info("httpLogin: in httpLogin!")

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

	slog.Info("httpLogin: unmarshaled request body", "username contents", userData)

	var username string
	for _, value := range userData {
		username = value
		break
	}

	slog.Info("httpLogin: got username", "username", username)
	// generating random token and adding the token and username pair to the authenticator
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		slog.Error("httpLogin: error generating random token")
		http.Error(w, `"Unable to generate random token"`, http.StatusBadRequest)
	}
	newToken := &token{tokenVal: hex.EncodeToString(b)[:15], createdAt: time.Now().UnixMilli()}
	authenticator.tokensToUsers[newToken] = username

	slog.Info("httpLogin: added token and username to map", "newToken", newToken)

	tokenMap := map[string]string{"token": newToken.tokenVal}
	jsonResp, err := json.Marshal(tokenMap)

	slog.Info("httpLogin: marshaled into json", "response", jsonResp)
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResp)
}
