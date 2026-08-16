# Bug 复现说明

## Bug 是什么

查询不存在的联系人时，`repository.ErrNotFound` 没有在错误链中保留下来，最终被 HTTP 层识别成 500，而不是预期的 404。

## 如何触发

在项目根目录执行：

```bash
go test ./...
```

或请求一个不存在的联系人 ID。

## 错误信息

```text
expected repository.ErrNotFound, got select contact: sql: no rows in result set
expected repository.ErrNotFound, got load contact for update: contact not found
```
