package api

import (
	"encoding/json"
	"errors"
	"io"
	"reflect"
)

// DecodeJSON reads one non-null JSON value. Use http.MaxBytesReader at the route
// boundary to enforce the endpoint's actual upload limit.
func DecodeJSON(body io.Reader, dst any, strict, useNumber bool) error {
	dest := reflect.ValueOf(dst)
	if dest.Kind() != reflect.Pointer || dest.IsNil() {
		return &json.InvalidUnmarshalError{Type: reflect.TypeOf(dst)}
	}
	if body == nil {
		return io.EOF
	}
	dec := json.NewDecoder(body)
	if strict {
		dec.DisallowUnknownFields()
	}
	if useNumber {
		dec.UseNumber()
	}
	// Decoding into an interface holding a pointer retains custom UnmarshalJSON
	// and lets us distinguish a top-level null without a second copy of the body.
	if err := dec.Decode(&dst); err != nil {
		return err
	}
	if dst == nil {
		return errors.New("null body")
	}
	// A Token is enough to reject another value without building its object tree.
	if _, err := dec.Token(); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("expected one JSON value")
	}
	return nil
}
