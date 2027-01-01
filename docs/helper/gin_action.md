# GinActionImpl

`NewGinActionImpl(c).BindParam(&dto)` 接收非空指针。包含 uri 标签的 DTO 使用按类型缓存的绑定计划，支持嵌入字段。正文、显式 form/query 参数与路径依次处理，最后统一校验。缺少必需的路径段时，正文不能替代它。

```go
type UpdateItem struct {
    helper.BaseRequest
    ID   uint   `uri:"id" json:"-" binding:"required,gt=0"`
    Name string `json:"name" binding:"required"`
    View string `form:"view" json:"-"`
}
```

JSON 正文须为单个非 null 值，传输长度未知时也会读取。跨来源重名、文件字段和自定义媒体类型可以通过 HandleCustom 处理。常规 GET 查询使用 Gin 的 form 标签。无效格式返回 400，字段校验失败返回 412。

成功响应调用 Success 或 SuccessWithMessage。普通 error 经过统一处理后只返回通用错误。需要对外提供业务码时构造 ErrorModel，字符串消息必须已经过审核。请勿直接返回数据库错误内容。
