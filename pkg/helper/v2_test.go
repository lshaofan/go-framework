package helper

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type TestPath struct {
	ID uint `uri:"id" binding:"required"`
}
type mixed struct {
	BaseRequest
	TestPath
	Name  string `json:"name" binding:"required"`
	Limit int    `form:"limit"`
}

func testCtx(path, query, body string) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("PATCH", "/item"+query, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: path}}
	return c
}
func TestMixedBinding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		path, query, body string
		ok                bool
	}{
		{"7", "?limit=2&ID=8&Name=query", `{"ID":42,"name":"body"}`, true},
		{"7", "?limit=2", `{"name":"body"}`, true},
		{"bad", "", `{"ID":7,"name":"body"}`, false},
		{"7", "?limit=bad", `{"name":"body"}`, false},
		{"7", "", `{"name":"body"}{}`, false},
		{"7", "", `{"name":"body","limit":"bad"}`, false},
		{"7", "?limit=%xx", `{"name":"body"}`, false},
	} {
		c := testCtx(tc.path, tc.query, tc.body)
		c.Request.ContentLength = -1
		var got mixed
		err := NewGinActionImpl(c).BindParam(&got)
		if (err == nil) != tc.ok || tc.ok && (got.ID != 7 || got.Name != "body" || got.Limit != 2) {
			t.Errorf("%+v got %+v err %v", tc, got, err)
		}
	}
}
func TestContextCancellationAndPrivateFailure(t *testing.T) {
	c := testCtx("7", "", "")
	ctx, cancel := context.WithCancel(c.Request.Context())
	cancel()
	c.Request = c.Request.WithContext(ctx)
	req := new(BaseRequest)
	_, err := NewBaseAction(c).PrepareRequest(req, func(ctx context.Context, _ *gin.Context) context.Context { return ctx })
	if err != nil || !errors.Is(req.GetContext().Err(), context.Canceled) {
		t.Error("request cancellation lost")
	}
	r := NewDefaultResult()
	r.SetError(errors.New("internal DB details"))
	if r.Err.HttpStatus != 500 || strings.Contains(r.Err.Message, "internal") {
		t.Error("private error leaked")
	}
	if NewPageList[int]().Data == nil {
		t.Error("page must encode []")
	}
}
func BenchmarkMixed(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	for i := 0; i < b.N; i++ {
		c := testCtx("7", "?limit=2", `{"name":"body"}`)
		var x struct {
			ID    int    `uri:"id"`
			Name  string `json:"name"`
			Limit int    `form:"limit"`
		}
		if e := NewGinActionImpl(c).BindParam(&x); e != nil || x.ID != 7 || x.Name != "body" || x.Limit != 2 {
			b.Fatal(e, x)
		}
	}
}

func TestCauseIsInternal(t *testing.T) {
	cause := errors.New("internal-only")
	r := NewDefaultResult()
	r.SetError(cause)
	if !errors.Is(r.Err, cause) {
		t.Fatal("internal cause lost")
	}
	if strings.Contains(r.Err.Error(), cause.Error()) {
		t.Fatal("leaked cause")
	}
}
func TestJSONMustContainOneObject(t *testing.T) {
	type input struct {
		Name string `json:"name"`
	}
	for _, body := range []string{"null", `{"name":"ok"}{}`, `{"name":"ok"} trailing`} {
		c := testCtx("1", "", body)
		if NewGinActionImpl(c).BindParam(new(input)) == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestIDBeforeService(t *testing.T) {
	c := testCtx("1", "", "")
	req := new(BaseRequest)
	_, err := NewBaseAction(c).PrepareRequest(req, func(ctx context.Context, _ *gin.Context) context.Context { return ctx })
	if err != nil || c.Writer.Header().Get("X-Request-ID") == "" {
		t.Fatal("must start correlation before service")
	}
}
