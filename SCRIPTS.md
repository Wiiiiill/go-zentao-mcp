# 脚本快速参考

项目提供了多个脚本简化开发和测试流程。

## 📦 所有脚本

| 脚本 | Windows | Linux/macOS | 说明 |
|------|---------|-------------|------|
| **构建** | `scripts\build.bat` | `./scripts/build.sh` | 编译服务器 |
| **启动** | `scripts\start.bat` | `./scripts/start.sh` | 启动 MCP 服务 |
| **测试** | `scripts\test.bat` | `./scripts/test.sh` | 运行所有测试 |
| **调试** | `scripts\debug.bat` | `./scripts/debug.sh` | MCP Inspector 调试 |

---

## 🔨 构建脚本

### build.bat / build.sh

编译生成 `zentao-mcp-server.exe`

```bash
# Windows
scripts\build.bat

# Linux/macOS/Git Bash
./scripts/build.sh
```

**输出:**
```
========================================
Build successful!
========================================

Executable: zentao-mcp-server.exe
```

---

## 🚀 启动脚本

### start.bat / start.sh

启动 MCP 服务器（通过 stdio）

```bash
# Windows
scripts\start.bat

# Linux/macOS/Git Bash
./scripts/start.sh
```

**功能:**
- ✅ 自动构建最新版本
- ✅ 设置环境变量
- ✅ 启动服务器
- ✅ 自动登录禅道

**输出:**
```
========================================
Starting Zentao MCP Server...
========================================

Server config:
  URL: http://222.186.21.167:8083/api.php/v1
  Account: admin

Server is running via stdio...
```

**使用场景:**
- MCP 客户端连接
- 命令行测试
- 集成到其他工具

---

## 🧪 测试脚本

### test.bat

运行所有测试并生成覆盖率报告

```bash
# Windows
scripts\test.bat

# Linux/macOS/Git Bash
./scripts/test.bat
```

**功能:**
- ✅ 运行 11 个单元测试
- ✅ 运行 16 个集成测试（覆盖所有 MCP 工具）
- ✅ 生成覆盖率报告

**输出:**
```
[1/3] Running unit tests...
✓ 11 tests passed

[2/3] Running integration tests...
✓ 16 MCP tools tested

[3/3] Generating coverage report...
✓ Total coverage: 7.4%
```

---

## 🔍 调试脚本

### debug.bat / debug.sh

使用 MCP Inspector 可视化调试

```bash
# Windows
scripts\debug.bat

# Linux/macOS/Git Bash
./scripts/debug.sh
```

**功能:**
- ✅ 自动构建服务器
- ✅ 启动 MCP Inspector
- ✅ 浏览器中打开调试界面
- ✅ 实时测试工具

**前提:** 需要安装 Node.js

**Inspector 界面:**
- 📋 查看所有 18 个工具
- 🔧 测试工具调用
- 📊 查看请求/响应
- 🔍 调试 JSON-RPC 通信

---

## 🎯 常用工作流

### 1. 首次使用

```bash
# 1. 构建
scripts\build.bat

# 2. 测试
scripts\test.bat

# 3. 调试
scripts\debug.bat
```

### 2. 开发流程

```bash
# 修改代码后

# 1. 测试
scripts\test.bat

# 2. 调试验证
scripts\debug.bat
```

### 3. 生产部署

```bash
# 1. 测试通过
scripts\test.bat

# 2. 构建
scripts\build.bat

# 3. 部署 zentao-mcp-server.exe
```

---

## ⚙️ 配置

所有脚本使用相同的配置（来自 `config/mcp-config.example.json`）:

```json
{
  "ZENTAO_BASE_URL": "http://your-zentao-server/api.php/v1",
  "ZENTAO_ACCOUNT": "your-account",
  "ZENTAO_PASSWORD": "your-password"
}
```

**修改配置:**
编辑各个脚本中的环境变量部分。

---

## 📚 更多信息

- [README.md](README.md) - 项目总览
- [TEST.md](TEST.md) - 测试文档
- [scripts/README.md](scripts/README.md) - 脚本详细说明

