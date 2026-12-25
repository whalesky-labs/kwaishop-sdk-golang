// Package message decodes encrypted KwaiShop push notifications.
package message

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"

	"github.com/whalesky-labs/kwaishop-sdk-golang/types"
)

const Acknowledgement = `{"result":1}`

var ErrInvalidMessage = errors.New("kwaishop: invalid message")

type Event struct {
	EventID    string   `json:"eventId"`
	BizID      types.ID `json:"bizId"`
	UserID     types.ID `json:"userId"`
	OpenID     string   `json:"openId"`
	AppKey     string   `json:"appKey"`
	Event      string   `json:"event"`
	Info       string   `json:"info"`
	CreateTime int64    `json:"createTime"`
	Test       bool     `json:"test"`
}

// Decode accepts a Base64-encoded AES key and the text/plain POST body.
func Decode(privateKey string, body []byte) ([]Event, error) {
	key, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return nil, ErrInvalidMessage
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrInvalidMessage
	}
	data, err := base64.StdEncoding.DecodeString(string(bytes.TrimSpace(body)))
	if err != nil || len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return nil, ErrInvalidMessage
	}
	// PlatformEventSecurityUtil uses a zero IV and PKCS padding.
	cipher.NewCBCDecrypter(block, make([]byte, aes.BlockSize)).CryptBlocks(data, data)
	padding := int(data[len(data)-1])
	if padding < 1 || padding > aes.BlockSize {
		return nil, ErrInvalidMessage
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, ErrInvalidMessage
		}
	}
	return Parse(data[:len(data)-padding])
}

// Parse reads a decrypted single event, heartbeat or batch. Unknown event names retain their Info.
func Parse(plain []byte) ([]Event, error) {
	plain = bytes.TrimSpace(plain)
	if len(plain) > 0 && plain[0] == '{' {
		plain = append(append([]byte{'['}, plain...), ']')
	}
	var events []Event
	if json.Unmarshal(plain, &events) != nil || len(events) == 0 {
		return nil, ErrInvalidMessage
	}
	for _, event := range events {
		if !event.Test && event.Event == "" {
			return nil, ErrInvalidMessage
		}
	}
	return events, nil
}

func (e Event) DecodeInfo(dst any) error { return json.Unmarshal([]byte(e.Info), dst) }
