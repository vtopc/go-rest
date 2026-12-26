package interceptors_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vtopc/go-rest/interceptors"
)

func TestSetReqHeaderNilHeaderAndCallerUnchanged(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "bar", r.Header.Get("foo"))
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := server.Client()
	require.NoError(t, interceptors.SetReqHeader(client, "foo", "bar"))

	// Manually built request with a nil Header map: must not panic.
	u, err := url.Parse(server.URL)
	require.NoError(t, err)
	req := &http.Request{Method: http.MethodGet, URL: u}
	_, err = client.Do(req)
	require.NoError(t, err)
	assert.Nil(t, req.Header, "interceptor must not mutate the caller's request")
}

func TestSetReqContentType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, interceptors.ContentTypeHeaderValue, r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := server.Client()
	require.NoError(t, interceptors.SetReqContentType(client, interceptors.ContentTypeHeaderValue))

	req, err := http.NewRequest(http.MethodPost, server.URL, strings.NewReader(`{}`))
	require.NoError(t, err)
	_, err = client.Do(req)
	require.NoError(t, err)
}
