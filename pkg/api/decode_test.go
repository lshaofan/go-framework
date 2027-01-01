package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeDestinationAndShape(t *testing.T) {
	type input struct {
		N any `json:"n"`
	}
	for _, dst := range []any{nil, (*input)(nil), input{}, 3} {
		if err := DecodeJSON(strings.NewReader(`{"n":7}`), dst, true, false); err == nil {
			t.Errorf("accepted invalid destination %T", dst)
		}
	}
	var v input
	if err := DecodeJSON(strings.NewReader(`{"n":9007199254740993}`), &v, true, true); err != nil || v.N != json.Number("9007199254740993") {
		t.Fatalf("UseNumber got %#v err=%v", v, err)
	}
	for _, raw := range []string{"", "null", `{"extra":1}`, "{} 1", "{}{}", "{} invalid"} {
		if err := DecodeJSON(strings.NewReader(raw), &v, true, false); err == nil {
			t.Errorf("accepted invalid JSON %s", raw)
		}
	}
}

func TestDecodeTooLargePreservesCause(t *testing.T) {
	r := httptest.NewRequest("PATCH", "/", strings.NewReader("{}   "))
	var dst map[string]any
	err := DecodeJSON(http.MaxBytesReader(httptest.NewRecorder(), r.Body, 2), &dst, false, false)
	var large *http.MaxBytesError
	if !errors.As(err, &large) {
		t.Fatalf("size error lost: %v", err)
	}
}

func TestDecodeNullableTarget(t *testing.T) {
	type input struct {
		Name string `json:"name"`
	}
	for _, initial := range []*input{nil, {Name: "original"}} {
		dst := initial
		if err := DecodeJSON(strings.NewReader(" \nnull\t"), &dst, true, false); err == nil || dst != initial {
			t.Fatalf("null must be rejected without clearing target %p -> %p, err=%v", initial, dst, err)
		}
		if err := DecodeJSON(strings.NewReader(`{"name":"ok"}`), &dst, true, false); err != nil || dst == nil || dst.Name != "ok" {
			t.Fatalf("object not decoded %+v, err=%v", dst, err)
		}
		if err := DecodeJSON(strings.NewReader(`{"extra":4}`), &dst, true, false); err == nil {
			t.Fatal("strict option lost")
		}
	}
}
