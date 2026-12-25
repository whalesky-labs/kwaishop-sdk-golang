// Package spi verifies callbacks configured with the KwaiShop gateway signature fields.
package spi

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/url"

	"github.com/whalesky-labs/kwaishop-sdk-golang/internal/signature"
)

var ErrSignature = errors.New("kwaishop: invalid callback signature")

// Verify checks decoded form values before parsing param. Configure the expected
// algorithm locally, independently of signMethod supplied by the sender.
func Verify(values url.Values, signSecret, algorithm string) error {
	if values.Get("signMethod") != algorithm || values.Get("sign") == "" || values.Has("signSecret") {
		return ErrSignature
	}
	fields := make(map[string]string, len(values))
	for key, items := range values {
		if len(items) != 1 {
			return ErrSignature
		}
		fields[key] = items[0]
	}
	expected, err := signature.Sign(fields, signSecret)
	if err != nil || !hmac.Equal([]byte(expected), []byte(fields["sign"])) {
		return ErrSignature
	}
	return nil
}

// Decode verifies the configured form and unmarshals its JSON param field.
func Decode(values url.Values, signSecret, algorithm string, dst any) error {
	if err := Verify(values, signSecret, algorithm); err != nil {
		return err
	}
	return json.Unmarshal([]byte(values.Get("param")), dst)
}
