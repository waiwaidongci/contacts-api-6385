# Contacts API

一个使用 Go、Gin 和 SQLite 实现的联系人管理 API。项目按企业级 Go 目录结构组织，支持联系人增删改查、搜索、标签筛选、最近联系排序和统一分页。

## 功能

- 联系人字段：姓名、手机号、邮箱、公司、职位、备注、标签、最近联系时间
- 新增、查询、修改、删除联系人
- 按姓名或手机号模糊搜索
- 按标签筛选
- 默认按最近联系时间倒序排列
- 列表接口统一分页返回
- 手机号、邮箱格式校验放在 service 层

## 目录结构

```text
cmd/server/main.go
internal/config
internal/model
internal/repository
internal/service
internal/handler
internal/router
internal/middleware
migrations
```

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `HTTP_PORT` | `18010` | HTTP 服务端口 |
| `DB_PATH` | `contacts.db` | SQLite 数据库文件路径 |

## 运行

```bash
go mod tidy
go run ./cmd/server
```

默认监听 `http://localhost:18010`。

## API

### 健康检查

```http
GET /healthz
```

### 新增联系人

```http
POST /api/v1/contacts
Content-Type: application/json

{
  "name": "张三",
  "phone": "13800138000",
  "email": "zhangsan@example.com",
  "company": "ACME",
  "position": "工程师",
  "notes": "重要客户",
  "tags": ["客户", "VIP"],
  "last_contacted_at": "2026-08-16T10:00:00Z"
}
```

`last_contacted_at` 可选；新增时缺省为当前时间。

### 联系人列表

```http
GET /api/v1/contacts?page=1&page_size=20&search=张三&tag=VIP&sort=last_contacted_at
```

`sort` 可填 `last_contacted_at`（默认）或 `created_at`。

### 查询联系人

```http
GET /api/v1/contacts/{id}
```

### 修改联系人

```http
PUT /api/v1/contacts/{id}
Content-Type: application/json

{
  "name": "张三",
  "phone": "13800138000",
  "email": "zhangsan@example.com",
  "company": "ACME",
  "position": "高级工程师",
  "notes": "重要客户",
  "tags": ["客户"],
  "last_contacted_at": "2026-08-16T11:00:00Z"
}
```

### 删除联系人

```http
DELETE /api/v1/contacts/{id}
```

## 测试

```bash
go test ./...
```
