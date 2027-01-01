# HTTP 响应和服务返回值

`helper.Response` 是 `api.Response[any]` 的别名。业务 HTTP 接口使用 code、message、result 和 request_id。分页的数组为 result.data。通过 api.Write 写入时响应头 X-Request-ID 和正文一致。没有请求上下文的 NewResponse 只构造值，不负责发送。

`DefaultResult` 是内部服务返回值。SetData 设置数据，SetError 识别显式 ErrorModel，其他错误保留内部 cause 并返回通用提示。SetResponse 一次传入数据和错误。请由 HandleResult 选择成功或失败分支，避免直接序列化服务返回值。

`NewPageList[T]()` 初始化空数组。新接口可以直接使用 `api.Page[T]` 或 `api.CursorPage[T]`，零值在 JSON 中同样输出空数组。示例见 [README](../../README.md)。
