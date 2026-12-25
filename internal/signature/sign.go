// Package signature implements the KwaiShop gateway's two signing algorithms.
package signature

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
)

const (
	HMACSHA256 = "HMAC_SHA256"
	MD5        = "MD5"
)

// Sign operates on the exact, unescaped field values. Binary parts never enter fields.
func Sign(fields map[string]string, secret string) (string, error) {
	if secret == "" {
		return "", errors.New("kwaishop: missing signSecret")
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		if k != "sign" && k != "signSecret" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var text strings.Builder
	for _, k := range keys {
		text.WriteString(k)
		text.WriteByte('=')
		text.WriteString(fields[k])
		text.WriteByte('&')
	}
	text.WriteString("signSecret=")
	text.WriteString(secret)
	switch fields["signMethod"] {
	case HMACSHA256:
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(text.String()))
		return base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
	case MD5:
		digest := md5.Sum([]byte(text.String()))
		return hex.EncodeToString(digest[:]), nil
	default:
		return "", errors.New("kwaishop: unsupported signMethod")
	}
}
