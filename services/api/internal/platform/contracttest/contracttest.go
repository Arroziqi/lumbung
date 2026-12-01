// Package contracttest validates HTTP responses against contracts/openapi/openapi.yaml
// (testing strategy §8: contract tests). Test-only helper.
package contracttest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

var (
	once   sync.Once
	doc    *openapi3.T
	router routers.Router
	errLd  error
	mu     sync.Mutex
	seen   = map[string]bool{}
)

func load() {
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "../../../../../contracts/openapi/openapi.yaml")
	d, err := openapi3.NewLoader().LoadFromFile(path)
	if err != nil {
		errLd = err
		return
	}
	doc = d
	if err = doc.Validate(context.Background()); err != nil {
		errLd = err
		return
	}
	doc.Servers = openapi3.Servers{{URL: "http://api.test/api/v1"}}
	router, errLd = gorillamux.NewRouter(doc)
}

// Check fails the test if rec does not match the contract for req's operation.
// It returns the operationId so suites can assert coverage.
func Check(t testing.TB, req *http.Request, body []byte, rec *httptest.ResponseRecorder) string {
	t.Helper()
	once.Do(load)
	if errLd != nil {
		t.Fatalf("load contract: %v", errLd)
	}
	u := *req.URL
	u.Scheme, u.Host = "http", "api.test"
	r2 := req.Clone(context.Background())
	r2.URL = &u
	r2.Body = io.NopCloser(bytes.NewReader(body))
	route, params, err := router.FindRoute(r2)
	if err != nil {
		t.Fatalf("%s %s: not in contract: %v", req.Method, req.URL.Path, err)
	}
	in := &openapi3filter.RequestValidationInput{Request: r2, PathParams: params, Route: route,
		Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc}}
	out := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: in, Status: rec.Code, Header: rec.Header(),
		Options: &openapi3filter.Options{IncludeResponseStatus: true},
	}
	out.SetBodyBytes(rec.Body.Bytes())
	if err := openapi3filter.ValidateResponse(context.Background(), out); err != nil {
		t.Errorf("%s %s → %d does not match the contract: %v\nbody: %s", req.Method, req.URL.Path, rec.Code, err, rec.Body.String())
	}
	mu.Lock()
	seen[route.Operation.OperationID] = true
	mu.Unlock()
	return route.Operation.OperationID
}

// Covered reports whether a response of operationID was checked in this process.
func Covered(operationID string) bool {
	mu.Lock()
	defer mu.Unlock()
	return seen[operationID]
}
