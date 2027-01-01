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
	// A non-null value is decoded into the original target (including custom
	// UnmarshalJSON methods). null clears only this outer pointer, even when
	// the caller supplied a pointer-to-pointer. No second copy of the body.
	holder := reflect.New(dest.Type())
	holder.Elem().Set(dest)
	if err := dec.Decode(holder.Interface()); err != nil {
		return err
	}
	if holder.Elem().IsNil() {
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
