# 禅道 MCP 服务器

基于 Go 实现的禅道 MCP (Model Context Protocol) 服务器。

[![zread](https://img.shields.io/badge/Ask_Zread-_.svg?style=flat&color=00b0aa&labelColor=000000&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB3aWR0aD0iMTYiIGhlaWdodD0iMTYiIHZpZXdCb3g9IjAgMCAxNiAxNiIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj4KPHBhdGggZD0iTTQuOTYxNTYgMS42MDAxSDIuMjQxNTZDMS44ODgxIDEuNjAwMSAxLjYwMTU2IDEuODg2NjQgMS42MDE1NiAyLjI0MDFWNC45NjAxQzEuNjAxNTYgNS4zMTM1NiAxLjg4ODEgNS42MDAxIDIuMjQxNTYgNS42MDAxSDQuOTYxNTZDNS4zMTUwMiA1LjYwMDEgNS42MDE1NiA1LjMxMzU2IDUuNjAxNTYgNC45NjAxVjIuMjQwMUM1LjYwMTU2IDEuODg2NjQgNS4zMTUwMiAxLjYwMDEgNC45NjE1NiAxLjYwMDFaIiBmaWxsPSIjZmZmIi8%2BCjxwYXRoIGQ9Ik00Ljk2MTU2IDEwLjM5OTlIMi4yNDE1NkMxLjg4ODEgMTAuMzk5OSAxLjYwMTU2IDEwLjY4NjQgMS42MDE1NiAxMS4wMzk5VjEzLjc1OTlDMS42MDE1NiAxNC4xMTM0IDEuODg4MSAxNC4zOTk5IDIuMjQxNTYgMTQuMzk5OUg0Ljk2MTU2QzUuMzE1MDIgMTQuMzk5OSA1LjYwMTU2IDE0LjExMzQgNS42MDE1NiAxMy43NTk5VjExLjAzOTlDNS42MDE1NiAxMC42ODY0IDUuMzE1MDIgMTAuMzk5OSA0Ljk2MTU2IDEwLjM5OTlaIiBmaWxsPSIjZmZmIi8%2BCjxwYXRoIGQ9Ik0xMy43NTg0IDEuNjAwMUgxMS4wMzg0QzEwLjY4NSAxLjYwMDEgMTAuMzk4NCAxLjg4NjY0IDEwLjM5ODQgMi4yNDAxVjQuOTYwMUMxMC4zOTg0IDUuMzEzNTYgMTAuNjg1IDUuNjAwMSAxMS4wMzg0IDUuNjAwMUgxMy43NTg0QzE0LjExMTkgNS42MDAxIDE0LjM5ODQgNS4zMTM1NiAxNC4zOTg0IDQuOTYwMVYyLjI0MDFDMTQuMzk4NCAxLjg4NjY0IDE0LjExMTkgMS42MDAxIDEzLjc1ODQgMS42MDAxWiIgZmlsbD0iI2ZmZiIvPgo8cGF0aCBkPSJNNCAxMkwxMiA0TDQgMTJaIiBmaWxsPSIjZmZmIi8%2BCjxwYXRoIGQ9Ik00IDEyTDEyIDQiIHN0cm9rZT0iI2ZmZiIgc3Ryb2tlLXdpZHRoPSIxLjUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIvPgo8L3N2Zz4K&logoColor=ffffff)](https://zread.ai/Wiiiiill/go-zentao-mcp)

## 快速开始

### 1. 构建

```bash
# 手动构建
go build -o zentao-mcp-server.exe .

# 或使用构建脚本
scripts\build.bat
```

### 2. 配置

复制 `config/mcp-config.example.json` 到你的 MCP 配置目录，修改配置:

```json
{
  "mcpServers": {
    "zentao": {
      "command": "path/to/zentao-mcp-server.exe",
      "env": {
        "ZENTAO_BASE_URL": "http://your-zentao-server/api.php/v1",
        "ZENTAO_ACCOUNT": "your-account",
        "ZENTAO_PASSWORD": "your-password"
      }
    }
  }
}
```

### 3. 启动服务

```bash
# 直接运行
zentao-mcp-server.exe

# 或使用启动脚本（会自动构建）
scripts\start.bat
```

服务器将通过 stdio 运行，等待 MCP 客户端连接。

---

## 功能

支持 **82 个 MCP 工具** (完整覆盖所有禅道 API):

### 认证
- `zentao_login` - 登录获取 Token
- `zentao_set_token` - 设置 Token

### 用户管理
- `zentao_list_users` - 获取用户列表
- `zentao_get_user` - 获取用户详情
- `zentao_create_user` - 创建用户
- `zentao_delete_user` - 删除用户

### 项目集
- `zentao_list_programs` - 获取项目集列表
- `zentao_get_program` - 获取项目集详情

### 产品
- `zentao_list_products` - 获取产品列表
- `zentao_get_product` - 获取产品详情

### 项目
- `zentao_list_projects` - 获取项目列表
- `zentao_get_project` - 获取项目详情

### 需求
- `zentao_get_story` - 获取需求详情
- `zentao_list_product_stories` - 获取产品需求列表

### 任务
- `zentao_get_task` - 获取任务详情
- `zentao_list_execution_tasks` - 获取执行任务列表

### Bug
- `zentao_get_bug` - 获取 Bug 详情
- `zentao_list_product_bugs` - 获取产品 Bug 列表

## 测试

```bash
# 运行所有测试
go test ./test -v

# 运行单元测试
go test ./zentao -v

# 或使用测试脚本
scripts\test.bat
```

查看 [TEST.md](TEST.md) 了解详细测试说明。

## 调试

使用 MCP Inspector 进行可视化调试：

```bash
# Windows
scripts\debug.bat

# Linux/macOS/Git Bash  
./scripts/debug.sh
```

Inspector 会在浏览器中打开，提供：
- 实时测试所有 MCP 工具
- 查看请求/响应日志
- 调试 JSON-RPC 通信

**前提条件:** 需要安装 Node.js

## 脚本快速参考

| 功能 | 命令 | 说明 |
|------|------|------|
| 构建 | `scripts\build.bat` | 编译服务器 |
| 启动 | `scripts\start.bat` | 启动 MCP 服务 |
| 测试 | `scripts\test.bat` | 运行所有测试 |
| 调试 | `scripts\debug.bat` | MCP Inspector 调试 |

查看 [SCRIPTS.md](SCRIPTS.md) 了解详细说明。

## 项目结构

```
.
├── main.go              # 主程序
├── zentao/              # 禅道客户端
│   ├── client.go        # API 客户端
│   ├── types.go         # 类型定义
│   └── client_test.go   # 单元测试
├── test/                # 集成测试
│   ├── all_test.go      # 主测试（覆盖所有功能）
│   └── README.md        # 测试说明
├── config/              # 配置示例
├── scripts/             # 脚本工具
│   ├── build.bat/sh     # 构建脚本
│   ├── start.bat/sh     # 启动脚本
│   ├── test.bat         # 测试脚本
│   ├── debug.bat/sh     # 调试脚本
│   └── README.md        # 脚本说明
├── TEST.md              # 测试文档
└── SCRIPTS.md           # 脚本快速参考
```

## 部署到外网服务器

查看 [DEPLOYMENT.md](DEPLOYMENT.md) 了解详细部署指南。

### 快速部署

```bash
# 编辑配置
vim scripts/deploy.sh  # 修改服务器信息

# 运行部署脚本
./scripts/deploy.sh
```

支持部署方式：
- SSH 隧道部署（推荐）
- Docker 容器部署
- HTTP/WebSocket 包装

---

## 依赖

- Go 1.21+
- github.com/mark3labs/mcp-go

## License

MIT

