package helper

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zh_translations "github.com/go-playground/validator/v10/translations/zh"
)

type ListRequest struct {
	Page     int    `form:"page" json:"page" query:"page" binding:"required"`
	PageSize int    `form:"page_size" json:"page_size" query:"page_size" binding:"required"`
	Order    string `form:"order" json:"order" query:"order" msg:"排序" `
	Field    string `form:"field" json:"field" query:"field" msg:"排序字段" `
}

type Validate struct {
	uni      *ut.UniversalTranslator
	validate *validator.Validate
	trans    ut.Translator
}

var (
	validate     *Validate
	validateOnce sync.Once
)

func NewValidate() *Validate {
	if binding.Validator == nil {
		return nil
	}
	val, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok || val == nil {
		return nil
	}
	validateOnce.Do(func() {
		validate = &Validate{}
		//注册翻译器
		zh_ := zh.New()
		uni := ut.New(zh_, zh_)
		trans, _ := uni.GetTranslator("zh")
		//注册翻译器
		_ = zh_translations.RegisterDefaultTranslations(val, trans)
		validate.validate = val
		validate.uni = uni
		validate.trans = trans
	})
	return validate
}

type Request struct {
	validateTags []string
}

// GetValidateErr 获取校验错误信息 传入错误对象和对象 对象tag为json form uri query header
func (r *Request) GetValidateErr(err error, obj interface{}) *ErrorModel {
	var errs validator.ValidationErrors
	if !errors.As(err, &errs) || len(errs) == 0 {
		return NewErrorModel(ERROR, "请求参数格式错误", nil, http.StatusBadRequest)
	}
	v := NewValidate()
	if v == nil {
		return NewErrorModel(ERROR, "请求参数校验失败", nil, http.StatusPreconditionFailed)
	}
	first := errs[0]
	message := first.Translate(v.trans)
	t := reflect.TypeOf(obj)
	if t != nil && t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Struct {
		if f, ok := t.Elem().FieldByName(first.Field()); ok {
			for _, key := range r.validateTags {
				name, _, _ := strings.Cut(f.Tag.Get(key), ",")
				if name != "" && name != "-" {
					message = strings.Replace(message, first.Field(), name, 1)
					break
				}
			}
		}
	}
	return NewErrorModel(ERROR, message, nil, http.StatusPreconditionFailed)
}

func NewRequest() *Request {
	return &Request{
		validateTags: []string{"json", "form", "uri", "query", "header"},
	}
}
