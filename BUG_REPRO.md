# Bug 复现说明

## Bug 是什么

联系人列表分页计算错误，第二页会跳过正确区间，不带 `page` 参数时也没有按第一页返回。

## 如何触发

在项目根目录执行：

```bash
go test ./...
```

或创建多个联系人后请求 `GET /contacts?page=2&page_size=2`。

## 错误信息

```text
expected 2 contacts on page 2, got 0
expected default first page to return 2 contacts, got 1
```
