# 禅道独立 Agent Skill 指南

本文说明如何提供 **SKILL.md 形态的独立 Skill**，使其可在 **OpenClaw**、**Cursor**、**Claude Code** 等所有兼容 [AgentSkills](https://agentskills.io/) / SKILL.md 格式的 AI Agent 平台中使用。**本 Skill 与禅道 MCP 服务器无关联**，仅基于禅道开放 API（HTTP + JSON），Agent 只需具备发起 HTTP 请求的能力即可使用。

---

## 一、目标与定位

- **独立 Skill**：提供一份 **SKILL.md + references + examples**，教 Agent「何时、如何」通过**禅道开放 API**与禅道系统交互。
- **不依赖 MCP**：不要求配置或运行本仓库的 MCP 服务器；不涉及任何 `zentao_*` 工具。任何能发 HTTP 请求的平台（fetch、curl、内置 request 工具）均可使用。
- **与 MCP 的关系**：本仓库可同时提供禅道 MCP 服务器供 Cursor 等使用，但 **Skill 包本身完全独立**，可单独复制、分发到任意兼容 SKILL.md 的平台。

---

## 二、Skill 包结构（当前实现）

```
skill/
├── SKILL.md             # 必需：元数据 + 何时用 + 认证 + 路径速查
├── references/
│   └── api.md           # 禅道开放 API 路径与方法参考（无 MCP 内容）
└── examples.md          # 典型工作流示例（基于 HTTP 请求）
```

- **SKILL.md**：YAML frontmatter（`name`、`description`）+ 正文（何时用、前置条件、认证、常用路径速查、典型流程），正文建议 <500 行。
- **references/api.md**：完整 API 路径列表（tokens、users、programs、products、stories、projects、executions、tasks、bugs、builds、testcases、feedbacks、tickets 等），供 Agent 按需查阅。
- **examples.md**：如「登录 → 查产品需求」「创建任务」「更新 Bug 状态」等，全部用「POST/GET/PUT + 路径 + Body」描述，不出现 MCP 工具名。

正文中**一律使用正斜杠路径**（如 `references/api.md`），避免 `\`，以兼容多平台。

---

## 三、编写 SKILL.md 要点

### 3.1 Frontmatter（兼容所有平台）

只使用 **通用字段**：

```yaml
---
name: zentao-pm
description: 禅道项目管理：通过禅道开放 API 操作需求、任务、Bug、产品、项目、测试用例、反馈、工单。当用户提到禅道、zentao、需求、bug、任务、项目、产品、测试用例、反馈、工单或需要与禅道系统交互时使用；Agent 需具备发起 HTTP 请求的能力（如 fetch、curl、或平台提供的 request 工具）。
---
```

- **name**：小写、连字符，≤64 字符。
- **description**：第三人称、说清「做什么」和「何时用」；**不要**写「配置 MCP」「调用 zentao_* 工具」。

### 3.2 正文建议结构

- **何时使用**：用户提到禅道/需求/Bug/任务等时应用本 Skill。
- **前置条件**：用户提供禅道站点地址与账号/密码（或 Token）；Agent 能发起 HTTP 请求。
- **认证**：`POST {baseUrl}/tokens` 获取 Token，后续请求 Header 带 `Token`、`Content-Type: application/json`；Base URL 为 `{禅道站点}/api.php/v1`。
- **常用资源与路径速查**：表格列出登录、用户、项目集、产品、需求、项目、执行、任务、Bug、版本、测试用例、反馈、工单等路径。
- **典型流程**：先认证 → 按业务选 GET/POST/PUT/DELETE 路径；分页等见 references。
- **参考资料**：仅链接 `references/api.md`、`examples.md`，不链接任何 MCP 或 tools 列表。

---

## 四、兼容性注意事项

| 项目 | 说明 |
|------|------|
| **格式** | 仅用 name + description + 正文；references/、examples 可选。各平台都支持。 |
| **路径** | 使用 `references/xxx.md`，不要 Windows 反斜杠。 |
| **长度** | SKILL.md 正文建议 <500 行，详细 API 放到 references/api.md。 |
| **独立性** | 不提及 MCP、不提及 zentao_* 工具；仅描述 HTTP API。 |
| **OpenClaw** | 支持 AgentSkills；可选 metadata.openclaw（如 requires.env 仅需 ZENTAO_BASE_URL），非必须。 |
| **Cursor / Claude Code** | 兼容 SKILL.md 目录结构即可。 |

---

## 五、放置位置（各平台）

- **本仓库内**：保持 `skill/` 在根目录，README 中说明「复制到各平台 skills 目录」。
- **Cursor**：`.cursor/skills/zentao-pm/`（项目级）或 `~/.cursor/skills/zentao-pm/`（本机）。
- **OpenClaw**：`./skills/zentao-pm/` 或 `~/.openclaw/skills/zentao-pm/`；可打包为 `.skill` 或发布到 ClawHub。
- **其他兼容 AgentSkills 的平台**：按该平台文档将 `skill/` 内容放到其 skills 根目录下的 `zentao-pm/`。

---

## 六、总结

| 步骤 | 内容 |
|------|------|
| 1 | 在项目中维护 `skill/`：SKILL.md + references/api.md + examples.md |
| 2 | SKILL.md 仅描述「禅道开放 API」用法，不涉及 MCP 或 zentao_* 工具 |
| 3 | references/api.md 提供完整 API 路径与方法，examples.md 提供基于 HTTP 的工作流示例 |
| 4 | README 中说明「作为 Agent Skill 使用」及各平台放置路径，并注明「独立 Skill，与 MCP 无绑定」 |

按上述做法，本 Skill 即为**独立**的禅道 Agent 能力包，可在 OpenClaw、Cursor、Claude Code 等所有兼容 SKILL.md 的平台上使用，**与是否部署本仓库的禅道 MCP 服务器无关**。
