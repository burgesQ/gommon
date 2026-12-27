# gommon

[![Build Status](https://github.com/burgesQ/gommon/workflows/GoTest/badge.svg)](https://github.com/burgesQ/gommon/actions?query=workflow%3AGoTest)
[![codecov](https://codecov.io/gh/burgesQ/gommon/branch/master/graph/badge.svg)](https://codecov.io/gh/burgesQ/gommon)
[![GoDoc](http://img.shields.io/badge/go-documentation-blue.svg?style=flat-square)](http://godoc.org/github.com/burgesQ/gommon)
[![Go Report Card](https://goreportcard.com/badge/github.com/burgesQ/gommon?style=flat-square)](https://goreportcard.com/report/github.com/burgesQ/gommon)
[![License](http://img.shields.io/badge/license-mit-blue.svg?style=flat-square)](https://raw.githubusercontent.com/burgesQ/gommon/master/LICENSE)

Gommon provides Go packages for HTTP tests, TCP port selection and TLS configuration.
The module requires Go 1.22.0 or later.

## Packages

Import the packages you need under `github.com/burgesQ/gommon/`.

| Package | Purpose |
| --- | --- |
| [webtest](./webtest) | Send HTTP requests and check response status, headers and body. |
| [webtest/suite](./webtest/suite) | Build reusable HTTP test cases with chained methods. Import as `suite` to distinguish it from `webtest`. |
| [port](./port) | Find an available TCP port with `GetFree`. The listener closes before the function returns, so the port is not reserved. |
| [mtls](./mtls) | Build a TLS configuration from certificate paths and a client authentication level. |
| [mtls/cmd](./mtls/cmd) | Decode configuration strings into `mtls.Level` with a mapstructure hook. |
| [mtls/generate](./mtls/generate) | Generate a certificate authority and signed certificates. |

## Test an HTTP handler

In your Go module, run `go get github.com/burgesQ/gommon/webtest/suite`.
Save the following example as `health_test.go` in a package named `health`
and run `go test`.

```go
package health

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	suite "github.com/burgesQ/gommon/webtest/suite"
)

func TestHealth(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	suite.Run(t, server.URL, suite.Get200().Path("/health").Body("ok"))
}
```

`Get200` selects GET and expects status 200. `Path` is appended to the server URL,
and `Body` checks the entire response body. Use `Contains` instead for a substring.

## Test this repository

Run `go test ./...` from the repository root, or use `make test` for the short test run.

## Contributing

If you find any typo/misconfiguration/... please send me a PR or open an issue.

Also, while creating your Pull Request on GitHub, please write a description which gives the context and/or explains why you are creating it.

## Credit

To Frafos GmbH :tada: where I've writted most of that code.
