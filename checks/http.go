package checks

import (
	"context"
	"io"
	"net/http"
	"time"

	gosundheit "github.com/AppsFlyer/go-sundheit"
)

// HTTPCheckConfig configures a check for the response from a given URL.
// The only required field is `URL`, which must be a valid URL.
type HTTPCheckConfig struct {
	// CheckName is the health check name - must be a valid metric name.
	// CheckName is required
	CheckName string
	// URL is required valid URL, to be called by the check
	URL string
	// Method is the HTTP method to use for this check.
	// Method is optional and defaults to `GET` if undefined.
	Method string
	// Body is an optional request body to be posted to the target URL.
	Body BodyProvider
	// ExpectedStatus is the expected response status code, defaults to `200`.
	ExpectedStatus int
	// ExpectedBody is optional; if defined, operates as a basic "body should contain <string>".
	ExpectedBody string
	// Client is optional; if undefined, a new client will be created using "Timeout".
	Client *http.Client
	// Timeout is the timeout used for the HTTP request, defaults to "1s".
	Timeout time.Duration
	// Options allow you to configure the HTTP request with arbitrary settings, e.g. add request headers, etc.
	Options []RequestOption
}

// RequestOption configures the request with arbitrary settings, e.g. add request headers, etc.
type RequestOption func(r *http.Request)

type httpCheck struct {
	config         *HTTPCheckConfig
	successDetails string
}

// BodyProvider allows the users to provide a body to the HTTP checks. For example for posting a payload as a check.
type BodyProvider func() io.Reader

// NewHTTPCheck creates a new http check defined by the given config
func NewHTTPCheck(config HTTPCheckConfig) (check gosundheit.Check, err error) {
	_ = "STUB: not implemented"
	return *new(gosundheit.Check), nil
}

func (check *httpCheck) Name() string { _ = "STUB: not implemented"; return "" }

func (check *httpCheck) Execute(ctx context.Context) (details interface{}, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// fetchURL executes the HTTP request to the target URL, and returns a `http.Response`, error.
// It is the callers responsibility to close the response body
func (check *httpCheck) fetchURL(ctx context.Context) (*http.Response, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func configureHTTPOptions(req *http.Request, options []RequestOption) {
	_ = "STUB: not implemented"
	return
}
