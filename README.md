# go-framework v2

Go module 为 `github.com/lshaofan/go-framework/v2`，最低 Go 版本见 [go.mod](go.mod)。安装指定稳定版本可运行以下命令。

```sh
go get github.com/lshaofan/go-framework/v2@v2.0.1
go mod tidy
```

普通 JSON 服务可单独引入 `pkg/api`。框架不会自动创建认证端点或发布业务接口。

| 导入目录 | 使用场景 |
| --- | --- |
| `pkg/api` | 只依赖标准库。请求编号、强类型响应、分页和 JSON 解码 |
| `pkg/helper` | Gin Action、校验、错误映射和已有 GORM 工具 |
| `pkg/openapi` | 构建 OpenAPI 3.1 的响应定义。文档生成阶段调用，不在请求链路反射 DTO |

## 普通 JSON 接口

```go
import (
    "net/http"
    "github.com/lshaofan/go-framework/v2/pkg/api"
)

func product(w http.ResponseWriter, r *http.Request) {
    r = api.Begin(w, r)
    result := struct {
        ID string `json:"id"`
        Name string `json:"name"`
    }{"10001", "商品A"}
    if err := api.Write(w, http.StatusOK, api.Success(r.Context(), result)); err != nil {
        // 在此记录请求编号和错误类别，响应已提交，不再写第二次。
        return
    }
}
```

```json
{"code":0,"message":"成功","result":{"id":"10001","name":"商品A"},"request_id":"8b34577736f74e5498fc0b9e5b876f12"}
```

在最外层中间件调用 `api.Begin`，并把返回的请求传给后续处理器。客户端提供的同名头不会成为服务端编号。重复调用保留当前上下文里的同一编号。通过 `api.RequestID(ctx)` 关联业务日志。请求编号不承担身份认证或写操作去重。

业务错误使用 `api.Failure(ctx, code, publicMessage, detail)`，HTTP 状态码独立传给 `api.Write`。仅传可向用户展示的信息。api.Failure 的 result 为 null，按需提供 error_detail。已有 Gin 接口通过显式 ErrorModel 返回业务详情时，会保留该接口原有的 result。其文档应按实际错误 DTO 声明，不能直接套用仅允许 null 的 openapi.Error()。避免包装 OAuth、OIDC、原始文件流、CSV、回调和无内容响应。

## 生成 OpenAPI 3.1 文档

在仓库根目录运行 `go run ./examples/openapi > openapi.json`。这个[可运行示例](examples/openapi/main.go)定义商品列表、默认错误和请求编号响应头。引入 `pkg/openapi` 后可用 `NewDocument` 建立独立文档，在构建期补齐各接口的参数、响应和鉴权。显式空值用 `Schema{"type": "null"}`，传 nil 表示类型不限。

## 从 v1 迁移

1. 更新模块及 import 的 /v2 后缀。保留现有协议专用端点并盘点客户端。旧客户端使用裸 JSON 时，先联调双格式读取或协商响应格式。
2. Gin 项目保留 `helper.HandleRequest` 和 `helper.HandleCustom`。传给业务层的上下文继承请求取消及超时。参数绑定失败不得调用 service。混合请求按正文、显式 form/query、路径顺序合并，路径为准。声明 uri 的字段建议同时标注 json 和 form 为忽略。同名多来源有特殊规则时使用显式绑定。
3. `DefaultResult.SetError` 对未分类错误只公开通用提示。使用 errors.Is / errors.As 在内部追溯。显式 ErrorModel 的消息由业务层负责脱敏。
4. 通过 `openapi.JSONResponse("查询成功", openapi.Success(openapi.Page(item, false)))` 构建列表响应。item 可为内联 Schema 或引用。错误用 `openapi.Error()`。具体路由、权限、参数和返回 DTO 由各服务单独声明。
5. 运行 `go test ./...`、`go vet ./...`、`go test -race ./...`。同机同工具链运行 `go test ./pkg/... -run '^$' -bench . -benchmem -count 5` 比较基准。绑定用例包含请求和测试上下文的构造开销。

参阅[迁移说明](docs/MIGRATION.md)和 [Gin 开发指南](GO_FRAMEWORK_DEVELOPMENT_GUIDE.md)。
