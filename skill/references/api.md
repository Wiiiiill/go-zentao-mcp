# 禅道开放 API 参考

基于禅道开放 API（REST，JSON）。Base URL：`{禅道站点}/api.php/v1`。

## 认证

- **获取 Token**：`POST /tokens`  
  - Body：`{"account":"登录名","password":"密码"}`  
  - 响应：`{"token":"..."}`，后续请求 Header 加 `Token: <token>`。
- 所有请求需 `Content-Type: application/json`。

## 路径与方法一览

以下为相对 Base URL 的路径；`{id}` 为对应资源 ID。

### 认证
- `POST /tokens` — 登录获取 Token

### 用户
- `GET /user` — 当前用户信息
- `GET /users?page=&limit=` — 用户列表
- `GET /users/{id}` — 用户详情
- `POST /users` — 创建用户
- `PUT /users/{id}` — 更新用户
- `DELETE /users/{id}` — 删除用户

### 项目集
- `GET /programs` — 列表
- `GET /programs/{id}` — 详情
- `POST /programs` — 创建
- `PUT /programs/{id}` — 更新
- `DELETE /programs/{id}` — 删除

### 产品
- `GET /products` — 列表
- `GET /products/{id}` — 详情
- `POST /products` — 创建
- `PUT /products/{id}` — 更新
- `DELETE /products/{id}` — 删除
- `GET /products/{id}/releases` — 产品发布列表
- `GET /products/{id}/plans` — 产品计划列表
- `POST /products/{id}/plans` — 创建计划
- `GET /productplans/{id}` — 计划详情
- `PUT /productplans/{id}` — 更新计划
- `DELETE /productsplan/{id}` — 删除计划
- `POST /productplans/{id}/linkstories` — 计划关联需求
- `POST /productplans/{id}/unlinkstories` — 计划取消关联需求
- `POST /products/{id}/linkBugs` — 计划关联 Bug（路径以实际 API 为准）
- `POST /productplans/{id}/unlinkbugs` — 计划取消关联 Bug
- `GET /products/{id}/stories` — 产品需求列表
- `GET /products/{id}/bugs` — 产品 Bug 列表

### 需求
- `GET /stories/{id}` — 需求详情
- `GET /products/{id}/stories` — 产品需求列表
- `GET /projects/{id}/stories` — 项目需求列表
- `GET /executions/{id}/stories` — 执行需求列表
- `POST /stories` — 创建需求
- `PUT /stories/{id}` — 更新需求
- `DELETE /stories/{id}` — 删除需求
- `PUT /stories/{id}/change` — 变更需求

### 项目
- `GET /projects` — 列表
- `GET /projects/{id}` — 详情
- `POST /projects` — 创建
- `PUT /projects/{id}` — 更新
- `DELETE /projects/{id}` — 删除
- `GET /projects/{id}/releases` — 项目发布列表
- `GET /projects/{id}/builds` — 项目版本列表
- `GET /projects/{id}/executions` — 项目执行列表
- `POST /projects/{id}/executions` — 创建执行
- `GET /projects/{id}/testtasks` — 项目测试单列表

### 执行
- `GET /executions/{id}` — 执行详情
- `PUT /executions/{id}` — 更新执行
- `DELETE /executions/{id}` — 删除执行
- `GET /executions/{id}/tasks` — 执行任务列表
- `POST /executions/{id}/tasks` — 创建任务
- `GET /executions/{id}/builds` — 执行版本列表
- `GET /executions/{id}/stories` — 执行需求列表

### 任务
- `GET /tasks/{id}` — 任务详情
- `PUT /tasks/{id}` — 更新任务
- `DELETE /tasks/{id}` — 删除任务

### 版本
- `GET /builds/{id}` — 版本详情
- `POST /projects/{id}/builds` — 创建版本
- `PUT /builds/{id}` — 更新版本
- `DELETE /builds/{id}` — 删除版本

### Bug
- `GET /bugs/{id}` — Bug 详情
- `GET /products/{id}/bugs` — 产品 Bug 列表
- `POST /products/{id}/bugs` — 创建 Bug（路径以实际 API 为准，多为 POST 到与产品或项目相关端点）
- `PUT /bugs/{id}` — 更新 Bug
- `DELETE /bugs/{id}` — 删除 Bug

### 测试用例
- `GET /products/{id}/testcases` — 产品测试用例列表
- `GET /testcases/{id}` — 测试用例详情
- `POST /products/{id}/testcases` — 创建测试用例
- `PUT /testcases/{id}` — 更新测试用例
- `DELETE /testcases/{id}` — 删除测试用例

### 测试单
- `GET /testtasks` — 测试单列表
- `GET /projects/{id}/testtasks` — 项目测试单列表
- `GET /testtasks/{id}` — 测试单详情

### 反馈
- `GET /feedbacks` — 反馈列表
- `GET /feedbacks/{id}` — 反馈详情
- `POST /feedbacks` — 创建反馈
- `PUT /feedbacks/{id}` — 更新反馈
- `DELETE /feedbacks/{id}` — 删除反馈
- `PUT /feedbacks/{id}/assign` — 指派反馈
- `PUT /feedbacks/{id}/close` — 关闭反馈

### 工单
- `GET /tickets` — 工单列表
- `GET /tickets/{id}` — 工单详情
- `POST /tickets` — 创建工单
- `PUT /tickets/{id}` — 更新工单
- `DELETE /tickets/{id}` — 删除工单

## 请求体与参数

- 创建/更新类：请求体为 JSON，字段名与禅道界面或官方文档一致（如 `title`、`product`、`project`、`execution`、`story`、`name`、`estimate`、`status` 等）。
- 列表类：常见查询参数 `page`、`limit`、`status`、`orderBy` 等，具体以禅道官方 API 文档为准。
- 若某端点返回 401，检查 Token 是否有效、是否带在 Header 中。

## 官方文档

禅道版本不同可能略有差异，完整字段与枚举请参考禅道官方「开放 API」文档。
