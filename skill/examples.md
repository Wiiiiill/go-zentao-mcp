# 典型工作流示例（基于 HTTP API）

以下为「用户意图 → 调用 API」的示例，不依赖 MCP，由 Agent 自行发起 HTTP 请求。

## 1. 登录并查产品需求

- 用户：「用账号 admin 登录禅道，看下产品 1 的需求列表」
- 步骤：
  1. `POST {baseUrl}/tokens`，Body：`{"account":"admin","password":"用户提供的密码"}`，得到 `token`
  2. `GET {baseUrl}/products/1/stories`，Header：`Token: <token>`

## 2. 查需求详情并创建任务

- 用户：「给需求 3 建一个开发任务，执行 5」
- 步骤：
  1. `GET {baseUrl}/stories/3`，确认需求存在
  2. `POST {baseUrl}/executions/5/tasks`，Body 含 `name`、`story`(3)、`estimate` 等（按 API 文档字段）

## 3. 查 Bug 并更新状态

- 用户：「把 Bug 5 改成已解决」
- 步骤：
  1. `GET {baseUrl}/bugs/5`，查看当前状态与可改字段
  2. `PUT {baseUrl}/bugs/5`，Body 含 `status` 或 `resolution` 等（按禅道枚举值）

## 4. 创建需求并关联到计划

- 用户：「在产品 2 下新建需求，并加到计划 1 里」
- 步骤：
  1. `POST {baseUrl}/stories`，Body 含 `product`(2)、`title`、`description` 等，记下返回的 `id`
  2. `POST {baseUrl}/productplans/1/linkstories`，Body 含该需求 id（具体字段名以 API 为准）

## 5. 查项目执行与任务

- 用户：「项目 1 下有哪些执行？执行 2 里有哪些任务？」
- 步骤：
  1. `GET {baseUrl}/projects/1/executions`
  2. `GET {baseUrl}/executions/2/tasks`

## 6. 反馈与工单

- 用户：「列一下未关闭的反馈」「创建一条工单」
- 步骤：
  - 列表：`GET {baseUrl}/feedbacks`（可加查询参数如 status）
  - 创建工单：`POST {baseUrl}/tickets`，Body 含 title、description 等

---

所有请求需带 `Token` 头；`{baseUrl}` 为用户提供的禅道站点 + `/api.php/v1`。具体请求体字段以禅道官方 API 文档为准。
