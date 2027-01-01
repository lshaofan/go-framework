// Package api defines the wire contract without depending on an HTTP router or ORM.
package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

const RequestIDHeader = "X-Request-ID"

type requestIDKey struct{}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("cannot generate request ID")
	}
	return hex.EncodeToString(b[:])
}

// Begin assigns a server-generated ID once. Never treat incoming headers as trusted IDs.
func Begin(w http.ResponseWriter, r *http.Request) *http.Request {
	id := RequestID(r.Context())
	if id == "" {
		id = newID()
		r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id))
	}
	if w.Header().Get(RequestIDHeader) != id {
		w.Header().Set(RequestIDHeader, id)
	}
	return r
}

type Response[T any] struct {
	Code        int          `json:"code"`
	Message     string       `json:"message"`
	Result      T            `json:"result"`
	RequestID   string       `json:"request_id,omitempty"`
	ErrorDetail *ErrorDetail `json:"error_detail,omitempty"`
}
type ErrorDetail struct {
	Reason     string `json:"reason"`
	Retryable  bool   `json:"retryable"`
	Suggestion string `json:"suggestion,omitempty"`
}
type Page[T any] struct {
	Data     []T   `json:"data"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}
type CursorPage[T any] struct {
	Data       []T    `json:"data"`
	HasMore    bool   `json:"has_more"`
	NextCursor string `json:"next_cursor"`
}

func Success[T any](ctx context.Context, result T) Response[T] {
	return Response[T]{Message: "成功", Result: result, RequestID: RequestID(ctx)}
}

// Failure takes a public message only. Internal errors must be logged separately.
func Failure(ctx context.Context, code int, message string, detail *ErrorDetail) Response[any] {
	if code == 0 {
		code = -1
	}
	return Response[any]{Code: code, Message: message, RequestID: RequestID(ctx), ErrorDetail: detail}
}

// Write serializes before committing the status so a broken payload cannot become a 200.
func Write[T any](w http.ResponseWriter, status int, v Response[T]) error {
	if v.RequestID == "" {
		v.RequestID = w.Header().Get(RequestIDHeader)
	}
	if v.RequestID == "" {
		v.RequestID = newID()
	}
	if w.Header().Get(RequestIDHeader) != v.RequestID {
		w.Header().Set(RequestIDHeader, v.RequestID)
	}
	if status == 204 || status == 205 || status == 304 {
		w.WriteHeader(status)
		return nil
	}
	body, err := json.Marshal(v)
	if err != nil {
		status = http.StatusInternalServerError
		w.Header().Del("Content-Length")
		body, _ = json.Marshal(Response[any]{Code: -1, Message: "服务器内部错误", RequestID: v.RequestID})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, writeErr := w.Write(body)
	if err != nil {
		return err
	}
	return writeErr
}

// The zero-value page represents an empty collection, never JSON null.
func (p Page[T]) MarshalJSON() ([]byte, error) {
	type plain Page[T]
	if p.Data == nil {
		p.Data = []T{}
	}
	return json.Marshal(plain(p))
}
func (p CursorPage[T]) MarshalJSON() ([]byte, error) {
	type plain CursorPage[T]
	if p.Data == nil {
		p.Data = []T{}
	}
	return json.Marshal(plain(p))
}
