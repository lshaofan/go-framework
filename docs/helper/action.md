# Gin Action

普通业务请求使用 `helper.HandleRequest(c, req, serviceCall, ctxFunc)`。DTO 嵌入 `helper.BaseRequest`，服务返回 `*helper.DefaultResult`。Action 将业务数据放到外层 result，并在调用服务前完成绑定和请求上下文设置。

- `BaseAction.BindParam` 和 `HandleRequest` 使用同一套参数绑定规则。
- `PrepareRequest` 会先创建或继承请求编号，再按顺序执行绑定函数。自定义 ctxFunc 应继承传入的上下文。省略时传 nil，直接使用原请求上下文。
- `HandleCustom` 按调用方明确提供的函数绑定。没有传入函数时不读取正文。自定义处理器需要自行校验参数、限制正文大小和处理文件流。
- 绑定失败或上下文函数已经结束请求时不会调用服务。已提交的响应不再写第二次。

参见 [混合绑定](gin_action.md)、[错误模型](web_error.md) 和 [迁移说明](../MIGRATION.md)。
