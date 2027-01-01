package helper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/lshaofan/go-framework/v2/pkg/api"
)

func retain(ctx context.Context, _ *gin.Context) context.Context { return ctx }

func TestBaseActionBindUsesSamePlan(t *testing.T) {
	c := testCtx("7", "?limit=4", `{"ID":45,"name":"apple"}`)
	var req mixed
	if err := NewBaseAction(c).BindParam(&req, retain); err != nil || req.ID != 7 || req.Limit != 4 {
		t.Fatalf("BaseAction did not apply URI/query: %+v, %v", req, err)
	}
}

func TestNoValidatorStillRejectsTruncatedBody(t *testing.T) {
	old := binding.Validator
	defer func() { binding.Validator = old }()
	binding.Validator = nil
	for _, tc := range []struct {
		raw  string
		want bool
	}{
		{`{"name":"hello"}`, true}, {`{"name":`, false},
	} {
		var req mixed
		got := NewGinActionImpl(testCtx("4", "", tc.raw)).BindParam(&req)
		if (got == nil) != tc.want {
			t.Errorf("%s err=%v", tc.raw, got)
		}
	}
}

func TestRouteContextAndBinding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	calls := 0
	router.PATCH("/things/:id", func(c *gin.Context) {
		HandleRequest(c, &mixed{}, func(r IBaseRequest) *DefaultResult {
			calls++
			in := r.(*mixed)
			if in.ID != 12 || in.Name != "x" || in.Limit != 3 || api.RequestID(in.GetContext()) != c.Writer.Header().Get(api.RequestIDHeader) {
				t.Errorf("request %+v", in)
			}
			return &DefaultResult{Data: in.ID}
		}, retain)
	})
	for _, tc := range []struct {
		body   string
		status int
	}{{`{"name":"x","ID":88}`, 200}, {`{"name":"x"}{}`, 400}, {`null`, 400}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPatch, "/things/12?limit=3", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, r)
		var out Response
		if w.Code != tc.status || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.RequestID == "" || out.RequestID != w.Header().Get(api.RequestIDHeader) {
			t.Errorf("%d %s", w.Code, w.Body.String())
		}
	}
	if calls != 1 {
		t.Errorf("service calls=%d", calls)
	}
}

func TestPublicErrorAndRecovery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(GinException())
	router.GET("/error", func(c *gin.Context) {
		NewGinActionImpl(c).Error(fmt.Errorf("not public: %w", NewErrorModel(23005, "商品不可用", nil, 409)))
	})
	router.GET("/recover", func(c *gin.Context) {
		if api.RequestID(c.Request.Context()) == "" {
			t.Error("request ID not available to panic handler")
		}
		panic("private-diagnostic")
	})
	router.GET("/committed", func(c *gin.Context) {
		c.String(202, "done")
		panic("private-diagnostic")
	})
	for _, tc := range []struct {
		url          string
		status, code int
	}{{"/error", 409, 23005}, {"/recover", 500, -1}, {"/committed", 202, 0}} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", tc.url, nil))
		if w.Code != tc.status || w.Header().Get(api.RequestIDHeader) == "" {
			t.Errorf("%s status=%d headers=%v", tc.url, w.Code, w.Header())
		}
		if tc.url == "/committed" {
			if w.Body.String() != "done" {
				t.Error("double response")
			}
			continue
		}
		var out Response
		if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Code != tc.code || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), "not public") || out.RequestID != w.Header().Get(api.RequestIDHeader) {
			t.Errorf("%s payload=%q", tc.url, w.Body.String())
		}
	}
}

func TestJSONFormatValidationMessage(t *testing.T) {
	var in struct {
		Name string `json:"public_name,omitempty" binding:"required"`
	}
	err := NewGinActionImpl(testCtx("1", "", "{}")).BindParam(&in)
	if err == nil || !strings.Contains(err.Error(), "public_name") || strings.Contains(err.Error(), "omitempty") {
		t.Errorf("bad field message %v", err)
	}
}

func TestTypedNilDoesNotBecomeSuccess(t *testing.T) {
	var absent *ErrorModel
	result := NewDefaultResult()
	result.SetResponse("sensitive", absent)
	c := testCtx("1", "", "")
	NewBaseAction(c).HandleResult(result)
	if !result.IsError() || c.Writer.Status() != 500 || !errors.Is(result.GetError(), absent) {
		t.Fatal("an error interface containing a nil error must not produce success")
	}
}

func TestExplicitQueryAndDefaults(t *testing.T) {
	type filter struct {
		Limit int `query:"limit" binding:"required"`
	}
	var q filter
	c := testCtx("", "?limit=3", "")
	c.Request.Method = "GET"
	if err := NewGinActionImpl(c).BindParam(&q); err != nil || q.Limit != 3 {
		t.Errorf("query only %+v %v", q, err)
	}
	var body struct {
		Name  string `json:"name" binding:"required"`
		Limit int    `query:"limit" binding:"required"`
	}
	if err := NewGinActionImpl(testCtx("", "?limit=3", `{"name":"ok"}`)).BindParam(&body); err != nil || body.Limit != 3 || body.Name != "ok" {
		t.Errorf("post query %+v %v", body, err)
	}
	var only struct {
		ID    int `uri:"id" json:"-"`
		Limit int `query:"limit"`
	}
	if NewGinActionImpl(testCtx("4", "?limit=3", `{"name":`)).BindParam(&only) == nil {
		t.Error("malformed JSON ignored")
	}
	for _, tc := range []struct {
		raw, query string
		want       int
	}{
		{`{}`, "", 9}, {`{"limit":2}`, "?other=1", 2}, {`{"limit":0}`, "?page=3", 0}, {`{"limit":2}`, "?limit=4", 4},
	} {
		var got struct {
			ID    int `uri:"id" json:"-"`
			Limit int `json:"limit" form:"limit,default=9"`
			Page  int `form:"page"`
		}
		err := NewGinActionImpl(testCtx("4", tc.query, tc.raw)).BindParam(&got)
		if err != nil || got.Limit != tc.want {
			t.Errorf("input %+v got %+v %v", tc, got, err)
		}
	}
}
