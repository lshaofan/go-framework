# 从 v1.0.6 迁移至 v2.0.1

## 依赖

在应用的 Go 模块内更新导入路径，所有 `github.com/lshaofan/go-framework/pkg/...` 都改为 `github.com/lshaofan/go-framework/v2/pkg/...`。保留 v1 服务可以独立部署，不需要覆盖旧标签。应用应提交正式模块的 go.mod 和 go.sum，删除仅用于开发本框架的本地 replace。

```sh
go get github.com/lshaofan/go-framework/v2@v2.0.1
go mod tidy
go mod verify
go list -m github.com/lshaofan/go-framework/v2
go test ./...
go vet ./...
```

## 需要核对的行为

| 场景 | v2 行为 | 迁移动作 |
| --- | --- | --- |
| 普通业务 JSON | 保留 code、message 和 result，增加 request_id | 消费端允许新字段。分页数组位于 result.data |
| 请求身份 | 服务端通过 api.Begin 生成编号，响应头 X-Request-ID 与正文一致 | 后续处理使用返回的新请求。不要把请求编号用作身份、权限或幂等键 |
| 请求上下文 | PrepareRequest 从请求上下文开始 | 自定义函数继承传入的 ctx，保留取消和超时 |
| 混合绑定 | 正文、显式 form/query 和路径依次绑定，最后校验 | URL 参数声明 uri 标签，路径字段建议设置 json:"-"。同名字段用真实 HTTP 验证 |
| 无效输入 | 单次解码要求有效指针和单个非 null 值，混合参数格式错误返回 HTTP 400，字段校验失败返回 412 | 请求入口按接口设置 http.MaxBytesReader。文件与流使用专门处理器 |
| 服务返回错误 | ErrorModel 保留显式公开业务信息，未分类错误返回 HTTP 500 和业务码 -1 | 以 errors.Is 或 errors.As 判断内部原因，返回用户前清除内部细节 |
| 异常 | GinException 调用标准库 slog，日志仅记录错误类型、请求编号、请求方法及路由模板 | 按部署环境配置日志收集。已写入的响应不再重写 |

旧协议服务可以通过明确的内容协商渐进迁移。按 Accept 选择响应时设置 Vary，验证旧客户端、新客户端及同一资源的缓存行为。OAuth、OIDC、Webhook 回执、下载、事件流和无内容状态保留各自协议。

## 发布前验证

在同一份实际路由上验证路径、查询条件和 JSON 的冲突、分块请求、非法 JSON、空值、业务拒绝、序列化失败、请求取消及重复写入。用 `go test -race ./...` 检查并发回归。对照 [OpenAPI 3.1 示例](../examples/openapi/main.go) 和真实返回样本核对字段。性能对比应固定 Go 版本和机器，以多轮 `go test ./pkg/... -run '^$' -bench . -benchmem -count 5` 为准。
