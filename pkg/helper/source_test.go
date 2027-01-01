package helper

import (
	"net/http/httptest"
	"testing"
)

func TestMixedSources(t *testing.T) {
	for _, tc := range []struct {
		contentType, raw string
	}{
		{"application/x-www-form-urlencoded", "title=shirt&qty=7"},
		{"multipart/form-data; boundary=X", "--X\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nshirt\r\n--X\r\nContent-Disposition: form-data; name=\"qty\"\r\n\r\n7\r\n--X--\r\n"},
	} {
		var dst struct {
			ID    int    `uri:"id"`
			Title string `form:"title" binding:"required"`
			Qty   int    `form:"qty"`
			Page  int    `query:"page"`
		}
		c := testCtx("7", "?qty=42&page=10", tc.raw)
		c.Request.Header.Set("Content-Type", tc.contentType)
		c.Request.Method = "POST"
		if err := NewGinActionImpl(c).BindParam(&dst); err != nil || dst.ID != 7 || dst.Title != "shirt" || dst.Qty != 42 || dst.Page != 10 {
			t.Errorf("%s %+v err=%v", tc.contentType, dst, err)
		}
	}
}

func TestOnlyExplicitQueryKeysOverrideBody(t *testing.T) {
	var dst struct {
		Name   string `json:"name"`
		Filter string `query:"Name"`
	}
	c := testCtx("1", "?Name=picker", `{"name":"shirt"}`)
	if err := NewGinActionImpl(c).BindParam(&dst); err != nil || dst.Name != "shirt" || dst.Filter != "picker" {
		t.Errorf("field collision: %+v %v", dst, err)
	}
}

func TestEmbeddedDefaultsAndExplicitZero(t *testing.T) {
	type Pagination struct {
		Page int `form:"page,default=2"`
	}
	var dst struct {
		*Pagination
		ID int `uri:"id"`
	}
	c := testCtx("1", "", "")
	c.Request = httptest.NewRequest("GET", "/items/1?page=0", nil)
	if err := NewGinActionImpl(c).BindParam(&dst); err != nil || dst.Pagination == nil || dst.Page != 0 {
		t.Fatalf("embedded %+v %v", dst, err)
	}
}
