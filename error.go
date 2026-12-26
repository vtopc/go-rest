package rest

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ReqError request error.
type ReqError struct {
	// Req HTTP request
	Req *http.Request

	// Err is either an (*APIError) or *url.Error from (*http.Client).Do()
	Err error
}

// NewReqError builds ReqError
func NewReqError(req *http.Request, wrappedErr error) error {
	if req == nil {
		return errors.New("empty request")
	}

	return &ReqError{
		Req: req,
		Err: wrappedErr,
	}
}

// Error implements error interface
func (e *ReqError) Error() string {
	if e == nil {
		return "request failed: <nil>"
	}
	if e.Req == nil {
		return fmt.Sprintf("request failed: %v", withoutURL(e.Err))
	}
	url := "<nil>"
	if e.Req.URL != nil {
		url = e.Req.URL.Redacted()
	}
	return fmt.Sprintf("request %s %s failed: %v", e.Req.Method, url, withoutURL(e.Err))
}

// Unwrap provides compatibility for Go 1.13+ error chains.
func (e *ReqError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// APIError REST API error
type APIError struct {
	ExpectedStatusCodes []int

	// Resp HTTP response
	Resp *http.Response

	// Err is either error body or error from io.Copy.
	// TODO: be more specific?
	Err error
}

// Error implements error interface
func (e *APIError) Error() string {
	if e == nil {
		return "api error"
	}
	codes := make([]string, 0, len(e.ExpectedStatusCodes))
	for _, code := range e.ExpectedStatusCodes {
		codes = append(codes, strconv.Itoa(code))
	}
	statusCode := 0
	if e.Resp != nil {
		statusCode = e.Resp.StatusCode
	}
	return fmt.Sprintf("wrong status code (%d not in [%s]): %v",
		statusCode, strings.Join(codes, ", "), e.Err)
}

// Unwrap provides compatibility for Go 1.13+ error chains.
func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// withoutURL drops the raw URL that net/http put into their errors.
func withoutURL(err error) error {
	if err == nil {
		return nil
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return withoutURL(urlErr.Err)
	}

	return err
}

// TODO: uncomment or remove:
// // StatusCodeFromAPIError returns HTTP status code based on err from the (Client).Do(...).
// // `err` shouldn't be <nil>.
// func StatusCodeFromAPIError(err error) int {
// 	if err == nil {
// 		// It's not clear which status code to return in this case: 200, 201 or 204.
// 		// TODO: should it panic instead?
// 		return 0
// 	}
//
// 	var apiErr *APIError
// 	if errors.As(err, &apiErr) {
// 		return apiErr.ResponseStatusCode
// 	}
//
// 	// not an APIError type:
// 	return -1
// }
