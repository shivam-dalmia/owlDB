// This package defines an authenticator which acts as...
//   - a key value store mapping authentication tokens to users
//   - a token generator for new users
//   - a token checker to check presence/validity of tokens
package auth

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"time"

	"log/slog"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/concurrentList"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

// Maps tokens to users and allows tokens to expire after a period of time
type expiryAuthenticator struct {
	tokensToUsers concurrentList.SkipList[string, tokenData] // this structure should be concurrent
	now           func() int64                               // injectable current time dependency for testing purposes
}

// We need to know the corresponding user and expiry time of a token
type tokenData struct {
	user      string
	expiresAt int64
}

// Constructor for an empty expiryAuthenticator
func NewEAuth() expiryAuthenticator {
	return expiryAuthenticator{skiplist.New[string, tokenData](), func() int64 { return time.Now().UnixMilli() }}
}

// Add a user to the set of authenticated users, generate a token for them and return it
func (a expiryAuthenticator) AddUser(user string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		slog.Error("httpLogin: error generating random token")
	}
	newTokenData := tokenData{user: user, expiresAt: a.now() + time.Hour.Milliseconds()}
	tok := hex.EncodeToString(b)[:15]

	a.tokensToUsers.Upsert(tok, alwaysSet[string, tokenData](newTokenData))

	return tok
}

// Check if a token is in the set of authenticated users, returning if that token belongs to an authenticated user and said user's name
func (a expiryAuthenticator) CheckToken(token string) (string, bool) {
	tokenData, present := a.tokensToUsers.Find(token)
	if !present {
		return "", false
	}
	if tokenData.expiresAt < a.now() {
		a.Delete(token)
		return "", false
	}
	return tokenData.user, true
}

// Remove a token from the set of authenticated users
func (a expiryAuthenticator) Delete(token string) {
	a.tokensToUsers.Remove(token)
}

// Load user-token pairs from a json file where users are keys and their tokens are string values
func (a expiryAuthenticator) LoadTokens(tokenFile string) error {
	if tokenFile == "" {
		return nil
	}
	bytes, err := os.ReadFile(tokenFile)
	if err != nil {
		return err
	}
	var namesToToks map[string]string
	err = json.Unmarshal(bytes, &namesToToks)
	if err != nil {
		return err
	}

	for name, token := range namesToToks {
		a.tokensToUsers.Upsert(token, alwaysSet[string, tokenData](tokenData{user: name, expiresAt: a.now() + (time.Hour.Milliseconds() * 24)}))
	}
	return nil
}

// testing function that fast-forwards the clock for testing expiration
func (a *expiryAuthenticator) testFastForward() {
	a.now = func() int64 { return math.MaxInt64 }
}

// a utility function for working with skip lists where we always want to set a value and don't care about key or existence
func alwaysSet[K cmp.Ordered, V any](newData V) func(key K, currValue V, exists bool) (newValue V, err error) {
	return func(key K, currValue V, exists bool) (newValue V, err error) {
		return newData, nil
	}
}
