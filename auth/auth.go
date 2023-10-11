package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"time"

	"log/slog"
)

type expiryAuthenticator struct {
	tokensToUsers map[string]tokenData
	now           func() int64
}

type tokenData struct {
	user      string
	expiresAt int64
}

func NewEAuth() expiryAuthenticator {
	return expiryAuthenticator{make(map[string]tokenData), func() int64 { return time.Now().UnixMilli() }}
}

func (a *expiryAuthenticator) testFastForward() {
	a.now = func() int64 { return math.MaxInt64 }
}

func (a expiryAuthenticator) AddUser(user string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		slog.Error("httpLogin: error generating random token")
	}
	newTokenData := tokenData{user: user, expiresAt: a.now() + time.Hour.Milliseconds()}
	tok := hex.EncodeToString(b)[:15]
	a.tokensToUsers[tok] = newTokenData
	return tok
}

func (a expiryAuthenticator) CheckToken(token string) (string, bool) {
	tokenData, present := a.tokensToUsers[token]
	if !present {
		return "", false
	}
	if tokenData.expiresAt < a.now() {
		a.Delete(token)
		return "", false
	}
	return tokenData.user, true
}

func (a expiryAuthenticator) Delete(token string) {
	delete(a.tokensToUsers, token)
}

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
		a.tokensToUsers[token] = tokenData{user: name, expiresAt: a.now() + (time.Hour.Milliseconds() * 24)}
	}
	return nil
}
