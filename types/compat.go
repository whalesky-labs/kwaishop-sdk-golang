package types

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// Code accepts both numeric and symbolic enum values.
type Code = ID

// List also accepts a single element for APIs whose examples omit the array wrapper.
type List[T any] []T

func (list *List[T]) UnmarshalJSON(data []byte) error {
	if data[0] == '[' || bytes.Equal(data, []byte("null")) {
		return json.Unmarshal(data, (*[]T)(list))
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*list = List[T]{value}
	return nil
}

// Float32 accepts quoted material percentages as well as JSON numbers.
type Float32 float32

func (v *Float32) UnmarshalJSON(data []byte) error {
	if data[0] != '"' {
		return json.Unmarshal(data, (*float32)(v))
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	value, err := strconv.ParseFloat(text, 32)
	if err != nil {
		return err
	}
	*v = Float32(value)
	return nil
}
