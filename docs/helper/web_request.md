# 请求校验

`ListRequest` 的 page 和 page_size 都是必填项。允许省略分页时应使用自己的可选字段 DTO，并在业务层统一默认值和上限。

`Request.GetValidateErr` 将输入格式错误转为 HTTP 400，避免将解析器内部错误带到客户端。对于 validator 字段校验错误，返回 HTTP 412 和第一处错误的中文描述。字段名从 json、form、uri、query、header 标签中按顺序选择，忽略空白、选项和跳过标记。关闭 Gin 校验器后仍拒绝无效 JSON。

输入限制与业务权限各自独立。调用方应对请求体设置实际大小限制，使用可信上下文验证业务范围。详见 [绑定规则](gin_action.md)。
