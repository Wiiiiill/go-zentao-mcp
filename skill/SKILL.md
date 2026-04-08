---
name: zentao-pm
description: 禅道项目管理：通过禅道开放 API 操作需求、任务、Bug、产品、项目、测试用例、反馈、工单。当用户提到禅道、zentao、需求、bug、任务、项目、产品、测试用例、反馈、工单或需要与禅道系统交互时使用；Agent 需具备发起 HTTP 请求的能力（如 fetch、curl、或平台提供的 request 工具）。
---
# 禅道项目管理（独立 Skill）

## 何时使用

当用户提到**禅道 / zentao**，或需要查询/创建/更新**需求、任务、Bug、产品、项目、测试用例、反馈、工单**时，应用本 Skill。通过**禅道开放 API**（HTTP + JSON）与禅道系统交互，不依赖任何 MCP 或本地服务。

## 前置条件

- 用户需提供禅道**站点地址**（如 `http://your-zentao-host`）及**账号/密码**（或已获取的 **Token**）。
- Agent 所在环境能发起 **HTTP 请求**（如 fetch、curl、或平台内置的 request 工具）。

## 认证

1. **获取 Token**：`POST {baseUrl}/tokens`，Body：`{"account":"登录名","password":"密码"}`，响应中取 `token`。
2. **后续请求**：所有 API 请求在 Header 中加上 `Token: <上一步获得的 token>`，以及 `Content-Type: application/json`。
3. **Base URL**：`{禅道站点}/api.php/v1`，例如 `http://your-zentao-host/api.php/v1`。

## 常用资源与路径速查

| 资源 | 方法 | 路径示例 |
|------|------|----------|
| 登录 | POST | `/tokens` |
| 用户 | GET/POST/PUT/DELETE | `/users`, `/users/{id}`, `/user` |
| 项目集 | GET/POST/PUT/DELETE | `/programs`, `/programs/{id}` |
| 产品 | GET/POST/PUT/DELETE | `/products`, `/products/{id}` |
| 产品计划 | GET/POST/PUT/DELETE | `/products/{id}/plans`, `/productplans/{id}` |
| 需求 | GET/POST/PUT/DELETE | `/stories`, `/stories/{id}`, `/products/{id}/stories` |
| 项目 | GET/POST/PUT/DELETE | `/projects`, `/projects/{id}` |
| 执行 | GET/POST/PUT/DELETE | `/projects/{id}/executions`, `/executions/{id}` |
| 任务 | GET/POST/PUT/DELETE | `/executions/{id}/tasks`, `/tasks/{id}` |
| Bug | GET/POST/PUT/DELETE | `/products/{id}/bugs`, `/bugs/{id}` |
| 版本 | GET/POST/PUT/DELETE | `/projects/{id}/builds`, `/builds/{id}` |
| 测试用例 | GET/POST/PUT/DELETE | `/products/{id}/testcases`, `/testcases/{id}` |
| 测试单 | GET | `/testtasks`, `/projects/{id}/testtasks`, `/testtasks/{id}` |
| 反馈 | GET/POST/PUT/DELETE | `/feedbacks`, `/feedbacks/{id}`，另有 `/feedbacks/{id}/assign`, `/feedbacks/{id}/close` |
| 工单 | GET/POST/PUT/DELETE | `/tickets`, `/tickets/{id}` |

完整路径、请求体字段及分页参数见 [references/api.md](references/api.md)。

## 典型流程

1. **先认证**：POST `/tokens` 拿到 token，后续请求带 `Token` 头。
2. **按业务选路径**：查列表用 GET（如 `/products/{id}/stories`），创建用 POST（如 `/stories`），改/删用 PUT/DELETE。
3. **分页**：列表类接口通常支持 `page`、`limit` 等查询参数，见 references。

示例：查产品需求 → 创建任务、查 Bug 并更新状态等，见 [examples.md](examples.md)。

## 参考资料

- API 路径与请求说明：[references/api.md](references/api.md)
- 工作流示例：[examples.md](examples.md)
