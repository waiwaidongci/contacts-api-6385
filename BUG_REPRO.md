# Bug 复现说明

## Bug 是什么

同时按姓名搜索和标签筛选时过滤条件组合错误，并且标签序列化会丢掉最后一个标签，导致搜索结果和标签数据都不正确。

## 如何触发

在项目根目录执行：

```bash
go test ./...
```

或创建多个联系人后请求 `GET /contacts?search=Alice&tag=vip`。

## 错误信息

```text
expected only Alice, got []
expected only Alice, got total=2
expected 2 team contacts, got total=1 len=1
```
