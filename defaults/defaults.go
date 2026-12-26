package defaults

import (
	"net/http"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
)

func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout:   defaultTimeout,
		Transport: NewHTTPTransport(),
	}
}

func NewHTTPTransport() http.RoundTripper {
	// Return a clone so callers (e.g. interceptors wrapping it) cannot
	// mutate the shared http.DefaultTransport.
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		return t.Clone()
	}

	return http.DefaultTransport
}
