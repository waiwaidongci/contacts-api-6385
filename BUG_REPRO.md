# Bug 复现说明

## Bug 是什么

新增联系人省略 `last_contacted_at` 时会出现 nil 指针 panic，或写入零值时间；空标签也可能被返回成 nil，而不是空数组。

## 如何触发

在项目根目录执行：

```bash
go test ./... -count=20
```

或向 `POST /contacts` 发送不包含 `last_contacted_at` 和 `tags` 的 JSON 请求。

## 错误信息

```text
panic: runtime error: invalid memory address or nil pointer dereference
expected LastContactedAt to default to now, got 0001-01-01 00:00:00 +0000 UTC
expected Tags to be an empty slice, not nil
```
