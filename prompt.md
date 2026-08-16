# 项目：联系人管理API

从0做一个Go联系人管理API，用Gin和SQLite实现。联系人包含姓名、手机号、邮箱、公司、职位、备注和标签，支持新增修改删除、按姓名或手机号搜索、按标签筛选、最近联系排序。代码按Go企业项目结构组织：cmd/server/main.go、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/router、internal/middleware、migrations。手机号和邮箱格式校验放在service层，列表接口统一分页返回。
