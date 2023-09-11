package httpHandlers_test

import (
	"fmt"
	"net/http"
	"testing"

	"log/slog"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/httpHandlers"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/pathparsing"
)

type PathParserFunc func(pathname string) ([]string, error)

func (p PathParserFunc) ParsePath(pathname string) ([]string, error) {
	return p(pathname)
}

func serve(port int) (server http.Server) {
	server.Handler = httpHandlers.MakeOwlDBMux(PathParserFunc(pathparsing.ParsePath))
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

func testReq(port int, path string, meth string, t *testing.T) (resp *http.Response) {
	client := http.DefaultClient
	req, _ := http.NewRequest(meth, fmt.Sprintf("http://localhost:%d%s", port, path), nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Error("Failed making request")
	}
	return
}

func TestHttpPaths(t *testing.T) {
	var tests = []struct {
		path   string
		method string
		want   int
	}{
		{"/", "OPTIONS", http.StatusOK},
		{"/vinvinrevono", "POST", http.StatusNotFound},
		{"/auth", "POST", http.StatusOK},
		{"/auth", "DELETE", http.StatusOK},
		{"/auth", "GET", http.StatusMethodNotAllowed},
		{"/auth/", "DELETE", http.StatusNotFound},
		{"/v1/database", "PUT", http.StatusOK},
		{"/v1/database", "DELETE", http.StatusOK},
		{"/v1/database", "GET", http.StatusMethodNotAllowed},
		{"/v2/database", "DELETE", http.StatusNotFound},
		{"/v1/database/", "POST", http.StatusOK},
		{"/v1/database/", "GET", http.StatusOK},
		{"/v1/database/", "DELETE", http.StatusMethodNotAllowed},
		{"/v2/database/", "GET", http.StatusNotFound},
		{"/v1/database/document/collection/", "GET", http.StatusOK},
		{"/v1/database/document/collection/", "POST", http.StatusOK},
		{"/v1/database/document/collection/document/collection/document/collection/", "PUT", http.StatusOK},
		{"/v1/database/document/collection/", "DELETE", http.StatusOK},
		{"/v1/database/document/collection/", "PATCH", http.StatusMethodNotAllowed},
		{"/v1/database/document/collection", "GET", http.StatusNotFound},
		{"/v1/database/document/collection/doc", "GET", http.StatusOK},
		{"/v1/database/document", "PATCH", http.StatusOK},
		{"/v1/database/document/collection/document/collection/document/collection/doc", "PUT", http.StatusOK},
		{"/v1/database/document/collection/doc", "DELETE", http.StatusOK},
		{"/v1/database/document/collection/d", "POST", http.StatusMethodNotAllowed},
		{"/v1/database/document/", "GET", http.StatusNotFound},
	}
	port := 6969
	server := serve(port)
	defer server.Close()
	for _, tt := range tests {
		t.Run(fmt.Sprintf("(%s.%s...%d)", tt.path, tt.method, tt.want), func(t *testing.T) {
			ans := testReq(port, tt.path, tt.method, t)
			if ans.StatusCode != tt.want {
				t.Errorf("got %s, want %d", ans.Status, tt.want)
			}
		})
	}
}
