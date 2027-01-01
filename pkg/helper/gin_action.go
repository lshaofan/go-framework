package helper

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/lshaofan/go-framework/v2/pkg/api"
)

type GinActionImpl struct {
	c   *gin.Context
	res *Response
	req *Request
}

/** =================================response================================= */

func (g *GinActionImpl) returnJsonWithStatusOK() {
	g.respond(http.StatusOK, g.res)
}

// ThrowError 抛出错误
func (g *GinActionImpl) ThrowError(err *ErrorModel) {
	if err == nil || err.HttpStatus < 400 || err.HttpStatus > 599 || err.Code == SUCCESS {
		g.respond(http.StatusInternalServerError, NewResponse(ERROR, "服务器内部错误", nil))
		return
	}
	g.respond(err.HttpStatus, NewResponse(
		err.Code,
		err.Message,
		err.Result,
	))
}

// Error 失败
func (g *GinActionImpl) Error(err any) {
	switch value := err.(type) {
	case string:
		g.respond(http.StatusBadRequest, NewResponse(ERROR, value, nil))
	case error:
		var public *ErrorModel
		if errors.As(value, &public) {
			g.ThrowError(public)
			return
		}
		g.respond(http.StatusInternalServerError, NewResponse(ERROR, "服务器内部错误", nil))
	default:
		g.respond(http.StatusBadRequest, NewResponse(ERROR, "未知错误", nil))
	}
}

// ThrowValidateError 参数验证错误抛出异常
func (g *GinActionImpl) ThrowValidateError(err error) {
	//	判断是否为ErrorModel
	var errModel *ErrorModel
	if errors.As(err, &errModel) {
		g.ThrowError(errModel)
	} else {
		g.Error("请求参数格式错误")
	}
}

// Success 成功
func (g *GinActionImpl) Success(data any) {
	g.res = NewResponse(SUCCESS, Succeed, data)
	g.returnJsonWithStatusOK()
}

// CreateOK 创建成功
func (g *GinActionImpl) CreateOK() {
	g.res = NewResponse(SUCCESS, CreateSuccess, nil)
	g.returnJsonWithStatusOK()
}

// UpdateOK 更新成功
func (g *GinActionImpl) UpdateOK() {
	g.res = NewResponse(SUCCESS, UpdateSuccess, nil)
	g.returnJsonWithStatusOK()
}

// DeleteOK 删除成功
func (g *GinActionImpl) DeleteOK() {
	g.res = NewResponse(SUCCESS, DeleteSuccess, nil)
	g.returnJsonWithStatusOK()
}

// SuccessWithMessage 成功并返回消息
func (g *GinActionImpl) SuccessWithMessage(message string, data interface{}) {
	g.res = NewResponse(SUCCESS, message, data)
	g.returnJsonWithStatusOK()
}

// CreateOkWithMessage 创建成功并返回消息
func (g *GinActionImpl) CreateOkWithMessage(message string) {
	g.res = NewResponse(SUCCESS, message, nil)
	g.returnJsonWithStatusOK()
}

// UpdateOkWithMessage 更新成功并返回消息
func (g *GinActionImpl) UpdateOkWithMessage(message string) {
	g.res = NewResponse(SUCCESS, message, nil)
	g.returnJsonWithStatusOK()
}

// DeleteOkWithMessage 删除成功并返回消息
func (g *GinActionImpl) DeleteOkWithMessage(message string) {
	g.res = NewResponse(SUCCESS, message, nil)
	g.returnJsonWithStatusOK()
}

/** =================================request================================= */

func (g *GinActionImpl) respond(status int, res *Response) {
	g.c.Abort()
	if g.c.Writer.Written() {
		return
	}
	g.c.Request = api.Begin(g.c.Writer, g.c.Request)
	res.RequestID = api.RequestID(g.c.Request.Context())
	if err := api.Write(g.c.Writer, status, *res); err != nil {
		_ = g.c.Error(err)
	}
}

type bindPlan struct {
	paths, forms, queries fieldSource
	json                  bool
}

type fieldSource struct {
	tag       string
	fields    map[string][][]int
	defaults  bool
	selective bool
}

var plans sync.Map

func sourceFor(fields []reflect.StructField, tag string) fieldSource {
	s := fieldSource{tag: tag, fields: make(map[string][][]int)}
	for _, f := range fields {
		if !f.IsExported() {
			continue
		}
		name, opts, _ := strings.Cut(f.Tag.Get(tag), ",")
		if name == "" || name == "-" {
			continue
		}
		s.fields[name] = append(s.fields[name], f.Index)
		s.defaults = s.defaults || strings.Contains(opts, "default=")
	}
	// Gin also matches untagged Go field names. Never copy such a fallback
	// across sources when it collides with an explicit binding.
	s.selective = s.defaults
	for _, f := range fields {
		if f.IsExported() && f.Tag.Get(tag) == "" && len(s.fields[f.Name]) != 0 {
			s.selective = true
		}
	}
	return s
}

func planFor(t reflect.Type) *bindPlan {
	if cached, ok := plans.Load(t); ok {
		return cached.(*bindPlan)
	}
	fields := reflect.VisibleFields(t)
	p := &bindPlan{paths: sourceFor(fields, "uri"), forms: sourceFor(fields, "form"), queries: sourceFor(fields, "query")}
	for _, f := range fields {
		if name, ok := f.Tag.Lookup("json"); ok && f.IsExported() && name != "-" {
			p.json = true
			break
		}
	}
	actual, _ := plans.LoadOrStore(t, p)
	return actual.(*bindPlan)
}

func (s *fieldSource) bind(dst any, values url.Values) error {
	if len(s.fields) == 0 || len(values) == 0 {
		return nil
	}
	filtered := make(url.Values, len(s.fields))
	for name := range s.fields {
		if v, ok := values[name]; ok {
			filtered[name] = v
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return s.apply(dst, filtered)
}

func (s *fieldSource) apply(dst any, filtered url.Values) error {
	if !s.selective {
		return binding.MapFormWithTag(dst, filtered, s.tag)
	}

	// Defaults were already applied before the body. On subsequent passes
	// copy only present keys to preserve explicit values, including zero.
	v := reflect.ValueOf(dst).Elem()
	tmp := reflect.New(v.Type())
	if err := binding.MapFormWithTag(tmp.Interface(), filtered, s.tag); err != nil {
		return err
	}
	for key := range filtered {
		for _, index := range s.fields[key] {
			from, err := tmp.Elem().FieldByIndexErr(index)
			if err != nil {
				return err
			}
			to := v
			for _, n := range index {
				if to.Kind() == reflect.Pointer {
					if to.IsNil() {
						if !to.CanSet() {
							return errors.New("无法设置嵌入字段")
						}
						to.Set(reflect.New(to.Type().Elem()))
					}
					to = to.Elem()
				}
				to = to.Field(n)
			}
			if !to.CanSet() || !from.CanInterface() {
				return errors.New("无法设置参数")
			}
			to.Set(from)
		}
	}
	return nil
}

func (g *GinActionImpl) BindParam(param any) error {
	v := reflect.ValueOf(param)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("绑定参数必须是非空指针")
	}
	if v.Elem().Kind() != reflect.Struct {
		return g.bindNormalParams(param)
	}
	p := planFor(v.Elem().Type())
	if len(p.paths.fields) == 0 && len(p.queries.fields) == 0 && !(p.json && len(p.forms.fields) > 0 && g.c.ContentType() == binding.MIMEJSON) {
		return g.bindNormalParams(param)
	}
	if err := g.bindMixed(param, p); err != nil {
		return g.req.GetValidateErr(err, param)
	}
	if binding.Validator != nil {
		if err := binding.Validator.ValidateStruct(param); err != nil {
			return g.req.GetValidateErr(err, param)
		}
	}
	return nil
}

func (g *GinActionImpl) bindMixed(param any, p *bindPlan) error {
	r := g.c.Request
	for _, src := range []*fieldSource{&p.forms, &p.queries} {
		if src.defaults {
			if err := binding.MapFormWithTag(param, nil, src.tag); err != nil {
				return err
			}
		}
	}
	if r.Body != nil && r.Body != http.NoBody && r.ContentLength != 0 {
		switch g.c.ContentType() {
		case binding.MIMEPOSTForm:
			if err := r.ParseForm(); err != nil {
				return err
			}
			if err := p.forms.bind(param, r.PostForm); err != nil {
				return err
			}
		case binding.MIMEMultipartPOSTForm:
			if err := r.ParseMultipartForm(32 << 20); err != nil {
				return err
			}
			if err := p.forms.bind(param, r.MultipartForm.Value); err != nil {
				return err
			}
		case binding.MIMEJSON, "":
			if err := api.DecodeJSON(r.Body, param, binding.EnableDecoderDisallowUnknownFields, binding.EnableDecoderUseNumber); err != nil {
				return err
			}
		default:
			return errors.New("不支持的请求格式")
		}
	}
	if r.URL.RawQuery != "" {
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			return err
		}
		if err = p.forms.bind(param, q); err != nil {
			return err
		}
		if err = p.queries.bind(param, q); err != nil {
			return err
		}
	}
	// Apply authoritative URI values last. Missing segments cannot be supplied by the body.
	if len(p.paths.fields) == 0 {
		return nil
	}
	paths := make(url.Values, len(p.paths.fields))
	for key := range p.paths.fields {
		value, ok := g.c.Params.Get(key)
		if !ok || value == "" {
			return errors.New("缺少路径参数")
		}
		paths[key] = []string{value}
	}
	return p.paths.apply(param, paths)
}

func (g *GinActionImpl) bindNormalParams(param interface{}) error {
	var err error
	if g.c.Request.Method != http.MethodGet && g.c.ContentType() == binding.MIMEJSON {
		err = api.DecodeJSON(g.c.Request.Body, param, binding.EnableDecoderDisallowUnknownFields, binding.EnableDecoderUseNumber)
		if err == nil && binding.Validator != nil {
			err = binding.Validator.ValidateStruct(param)
		}
	} else {
		err = g.c.ShouldBind(param)
	}
	if err != nil {
		return g.req.GetValidateErr(err, param)
	}
	return nil
}

func NewGinActionImpl(c *gin.Context) *GinActionImpl {
	return &GinActionImpl{
		c:   c,
		req: NewRequest(),
	}
}
