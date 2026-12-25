// Package types defines common gateway fields, identifiers and uploads.
package types

import (
	"encoding/json"
	"errors"
)

// ID accepts JSON strings and integer literals without a floating-point conversion.
type ID string

func (id *ID) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*id = ""
		return nil
	}
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, (*string)(id))
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	for i, c := range n {
		if (c < '0' || c > '9') && !(i == 0 && c == '-') {
			return errors.New("kwaishop: expected integer ID")
		}
	}
	*id = ID(n)
	return nil
}

// File holds raw file bytes for a top-level multipart field.
type File struct {
	Name    string
	Content []byte
}

// Response contains the gateway fields shared by typed results.
type Response struct {
	Result   int    `json:"result"`
	Code     ID     `json:"code"`
	Msg      string `json:"msg"`
	SubCode  ID     `json:"sub_code"`
	SubMsg   string `json:"sub_msg"`
	ErrorMsg string `json:"error_msg"`
}
