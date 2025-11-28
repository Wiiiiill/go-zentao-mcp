# 脚本说明

## 构建脚本

### build.bat / build.sh
构建 MCP 服务器

```bash
# Windows
scripts\build.bat

# Linux/macOS/Git Bash
./scripts/build.sh
```

**功能:**
- 编译服务器生成 `zentao-mcp-server.exe`
- 显示构建结果和使用说明

---

## 启动脚本

### start.bat / start.sh
启动 MCP 服务器（stdio 模式）

```bash
# Windows
scripts\start.bat

# Linux/macOS/Git Bash
./scripts/start.sh
```

**功能:**
1. 自动构建最新服务器
2. 设置环境变量
3. 启动服务器（通过 stdio）
4. 自动登录（如果配置了凭据）

**使用场景:**
- 直接运行 MCP 服务器
- 集成到其他工具
- 手动测试服务器

**注意:** 服务器通过 stdio 与客户端通信，不会有可视化界面。

---

## 测试脚本

### test.bat
运行所有测试并生成覆盖率报告

```bash
# Windows
scripts\test.bat

# Git Bash
./scripts/test.bat
```

**功能:**
- 运行单元测试 (zentao/)
- 运行集成测试 (test/) - 覆盖所有 18 个 MCP 工具
- 生成覆盖率报告 (coverage.out)

---

## 调试脚本

### debug.bat / debug.sh
使用 MCP Inspector 调试服务器

```bash
# Windows
scripts\debug.bat

# Linux/macOS/Git Bash
./scripts/debug.sh
```

**功能:**
1. 自动构建服务器
2. 设置环境变量（使用 mcp-config.example.json 中的配置）
3. 启动 MCP Inspector
4. 在浏览器中打开调试界面

**前提条件:**
- 安装 Node.js (用于运行 npx)
- 首次运行会自动下载 MCP Inspector

**使用方法:**
1. 运行脚本启动 Inspector
2. 浏览器会自动打开调试界面
3. 在界面中可以：
   - 查看所有可用工具
   - 测试工具调用
   - 查看请求/响应
   - 实时调试 MCP 通信

**Inspector 界面功能:**
- 📋 工具列表：查看所有 18 个 MCP 工具
- 🔧 工具测试：直接调用工具并查看结果
- 📊 日志查看：实时查看服务器日志
- 🔍 请求追踪：查看完整的 JSON-RPC 通信

---

## 环境变量

所有脚本使用相同的配置（来自 `config/mcp-config.example.json`）:

```
ZENTAO_BASE_URL=http://your-zentao-server/api.php/v1
ZENTAO_ACCOUNT=your-account
ZENTAO_PASSWORD=your-password
```

如需修改配置，编辑脚本中的环境变量部分。

