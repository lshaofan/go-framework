package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContract(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set(RequestIDHeader, "spoof")
	w := httptest.NewRecorder()
	r = Begin(w, r)
	id := RequestID(r.Context())
	if id == "" || id == "spoof" || id != w.Header().Get(RequestIDHeader) || RequestID(Begin(w, r).Context()) != id {
		t.Fatal("ID mismatch")
	}
	if err := Write(w, 200, Success(r.Context(), 123)); err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if json.Unmarshal(w.Body.Bytes(), &v) != nil || v["request_id"] != id || v["code"] != float64(0) || v["result"] != float64(123) || v["message"] != "成功" || len(v) != 4 {
		t.Fatal(w.Body.String())
	}
	w = httptest.NewRecorder()
	if Write(w, 200, Success(r.Context(), make(chan int))) == nil || w.Code != 500 || !json.Valid(w.Body.Bytes()) {
		t.Fatal("bad JSON must not return 200")
	}
	w = httptest.NewRecorder()
	if Write(w, http.StatusNoContent, Success[any](r.Context(), nil)) != nil || w.Body.Len() > 0 || w.Code != 204 {
		t.Fatal("204")
	}
}

func BenchmarkSuccess(b *testing.B) {
	r := httptest.NewRequest("GET", "/", nil)
	data := make([]int, 100)
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		req := Begin(w, r)
		if err := Write(w, 200, Success(req.Context(), data)); err != nil {
			b.Fatal(err)
		}
	}
}
func TestZeroValuePages(t *testing.T) {
	for _, page := range []any{Page[int]{}, CursorPage[int]{}} {
		b, err := json.Marshal(page)
		var obj map[string]any
		if err != nil || json.Unmarshal(b, &obj) != nil || obj["data"] == nil {
			t.Errorf("nil data %s", b)
		}
	}
}

func TestWriteWithoutMiddleware(t *testing.T) {
	w := httptest.NewRecorder()
	if err := Write(w, 403, Response[any]{Code: 40301, Message: "无权限"}); err != nil {
		t.Fatal(err)
	}
	id := w.Header().Get(RequestIDHeader)
	var v Response[any]
	if json.Unmarshal(w.Body.Bytes(), &v) != nil || id == "" || v.RequestID != id || v.Code != 40301 || w.Code != 403 {
		t.Fatal(w.Body.String())
	}
}
