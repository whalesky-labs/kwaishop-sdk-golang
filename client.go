// Package kwaishop provides a concurrency-safe client for the KwaiShop open platform.
package kwaishop

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/whalesky-labs/kwaishop-sdk-golang/internal/api"
	"github.com/whalesky-labs/kwaishop-sdk-golang/internal/signature"
	"github.com/whalesky-labs/kwaishop-sdk-golang/types"
)

//go:generate python3 cmd/sdkgen/main.py

type (
	Option          = api.Option
	ID              = types.ID
	File            = types.File
	APIError        = api.APIError
	HTTPError       = api.HTTPError
	DecodeError     = api.DecodeError
	ValidationError = api.ValidationError
	TransportError  = api.TransportError
)

const (
	HMACSHA256 = signature.HMACSHA256
	MD5        = signature.MD5
)

// Ptr marks an optional field as present, even for false, zero or an empty string.
func Ptr[T any](value T) *T                     { return &value }
func WithHTTPClient(client *http.Client) Option { return api.WithHTTPClient(client) }
func WithTimeout(timeout time.Duration) Option  { return api.WithTimeout(timeout) }

// WithBaseURL changes the gateway and token endpoint origin, e.g. for a local test server.
func WithBaseURL(url string) Option       { return api.WithBaseURL(url) }
func WithSignMethod(method string) Option { return api.WithSignMethod(method) }

// Raw sends an unlisted JSON-parameter API and returns its complete response envelope.
func (c *Client) Raw(ctx context.Context, verb, method, accessToken string, params any) (json.RawMessage, error) {
	var raw json.RawMessage
	err := c.client.Call(ctx, api.Operation{Method: method, Verb: verb}, accessToken, params, &raw)
	return raw, err
}
