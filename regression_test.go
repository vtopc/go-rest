package rest

import (
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDoTypedNilPointerRejectedBeforeRequest(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()

	c := NewClient(server.Client())
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	var v *Struct
	err = c.Do(req, v)
	require.Error(t, err)
	assert.EqualError(t, err, "json: Unmarshal(nil *rest.Struct)")
	assert.False(t, called, "request must not be sent for a nil pointer target")
}

func TestDoNilRequest(t *testing.T) {
	assert.EqualError(t, NewClient(nil).Do(nil, &Struct{}), "empty request")
	// Nil request takes precedence over an invalid v.
	assert.EqualError(t, NewClient(nil).Do(nil, Struct{}), "empty request")
}

func TestDoZeroValueClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	var v Struct
	require.NoError(t, (&Client{}).Do(req, &v))
	assert.Equal(t, "ok", v.Status)
}

func TestDoNoContentWithPointer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	require.NoError(t, NewClient(server.Client()).Do(req, &Struct{}, http.StatusNoContent))
}

func TestDoGzipCaseInsensitiveEncoding(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "GZIP")
		gz := gzip.NewWriter(w)
		_, _ = gz.Write([]byte(`{"status":"ok"}`))
		require.NoError(t, gz.Close())
	}))
	defer server.Close()

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	var v Struct
	require.NoError(t, NewClient(server.Client()).Do(req, &v))
	assert.Equal(t, "ok", v.Status)
}

func TestErrorStringNilSafety(t *testing.T) {
	assert.NotPanics(t, func() { _ = (*ReqError)(nil).Error() })
	assert.NotPanics(t, func() { _ = (*APIError)(nil).Error() })
	assert.NotPanics(t, func() { _ = (&ReqError{}).Error() })
	assert.NotPanics(t, func() { _ = (&APIError{}).Error() })
	assert.NotPanics(t, func() { _ = (&ReqError{Req: &http.Request{}}).Error() })
	assert.EqualError(t, &APIError{}, "wrong status code (0 not in []): <nil>")
}
