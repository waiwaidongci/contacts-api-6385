# Bug 复现说明

## Bug 是什么

请求上下文在 HTTP handler、service 和 repository 之间没有正确向下传递。调用方已经取消或超时后，服务仍会继续执行数据库查询。

## 如何触发

在项目根目录执行：

```bash
go test ./... -count=20
```

或创建一个已取消的 `context.Context` 后调用联系人列表逻辑。

## 错误信息

```text
--- FAIL: TestContactServiceListPropagatesRequestContext
    contact_service_context_test.go:31: expected context cancellation to propagate, got <nil>
```
