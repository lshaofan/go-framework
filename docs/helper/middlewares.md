# Gin 异常处理

通过 `router.Use(helper.GinException())` 在处理器之前初始化或复用请求编号。异常发生时通过标准库 slog 记录请求编号、方法、路由模板及异常类型。中间件不记录请求正文、查询串和 panic 原始值，不要求容器文件系统可写。

响应尚未提交时返回 HTTP 500，业务码 -1。已开始写入的文件或流不会被附加 JSON。业务追踪使用 `api.RequestID(c.Request.Context())`。`PrintStack` 是独立调试函数，异常中间件不自动调用它。
