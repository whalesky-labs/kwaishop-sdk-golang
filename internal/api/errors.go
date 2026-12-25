package api

import (
	"fmt"

	"github.com/whalesky-labs/kwaishop-sdk-golang/types"
)

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "kwaishop: missing or invalid " + e.Field }

type TransportError struct{ cause error }

func (e *TransportError) Error() string { return "kwaishop: transport failed" }
func (e *TransportError) Unwrap() error { return e.cause }

type HTTPError struct{ StatusCode int }

func (e *HTTPError) Error() string { return fmt.Sprintf("kwaishop: HTTP %d", e.StatusCode) }

type DecodeError struct{ Field string }

func (e *DecodeError) Error() string { return "kwaishop: invalid response field " + e.Field }

type APIError struct {
	types.Response
	ErrorType  string
	StatusCode int
	Raw        []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("kwaishop: result=%d code=%s sub_code=%s %s %s", e.Result, e.Code, e.SubCode, e.ErrorMsg, e.SubMsg)
}

func (e *APIError) RateLimited() bool {
	switch e.Result {
	case 15, 16, 17, 1016, 1017, 802000:
		return true
	}
	return false
}
