# 测试与调试文档

## 构建和启动 🚀

### 构建服务器

```bash
# Windows
scripts\build.bat

# Linux/macOS/Git Bash
./scripts/build.sh
```

### 启动服务器

```bash
# Windows
scripts\start.bat

# Linux/macOS/Git Bash
./scripts/start.sh
```

服务器会自动构建并通过 stdio 运行。

---

## 快速测试 ⚡

```bash
# 运行所有测试（推荐）
go test ./test -v

# 或使用测试脚本
scripts\test.bat
```

## 调试服务器 🔍

使用 MCP Inspector 进行可视化调试：

```bash
# Windows
scripts\debug.bat

# Linux/macOS/Git Bash
./scripts/debug.sh
```

**MCP Inspector 功能:**
- 🔧 实时测试所有 MCP 工具
- 📊 查看请求/响应日志
- 🔍 调试 JSON-RPC 通信
- 📋 查看工具列表和参数

首次运行会自动安装 MCP Inspector（需要 Node.js）。

## 测试覆盖 ✅

### 所有 82 个 MCP 工具已注册:

1. ✅ **zentao_login** - 登录获取Token
2. ✅ **zentao_set_token** - 设置Token  
3. ✅ **zentao_list_users** - 获取用户列表
4. ✅ **zentao_get_user** - 获取单个用户
5. ✅ **zentao_list_programs** - 获取项目集列表
6. ✅ **zentao_get_program** - 获取项目集详情
7. ✅ **zentao_list_products** - 获取产品列表
8. ✅ **zentao_get_product** - 获取产品详情
9. ✅ **zentao_list_product_stories** - 获取产品需求列表
10. ✅ **zentao_list_product_bugs** - 获取产品Bug列表
11. ✅ **zentao_list_projects** - 获取项目列表
12. ✅ **zentao_get_project** - 获取项目详情
13. ✅ **zentao_get_story** - 获取需求详情
14. ✅ **zentao_list_execution_tasks** - 获取执行任务列表
15. ✅ **zentao_get_task** - 获取任务详情
16. ✅ **zentao_get_bug** - 获取Bug详情
17. ✅ **并发测试** - 验证并发安全
18. ✅ **错误处理** - 验证错误场景

## 测试配置

使用 `config/mcp-config.example.json` 中的默认配置:
- URL: `http://your-zentao-server/api.php/v1`
- 账号: `your-account`
- 密码: `your-password`

## 测试文件

```
test/
├── all_test.go          # 主测试文件（覆盖所有功能）
└── README.md            # 说明

zentao/
└── client_test.go       # 单元测试

scripts/
└── test.bat             # 测试脚本
```

## 测试结果示例

```
=== RUN   TestAllMCPTools
    ✓ Token: xxx
=== RUN   TestAllMCPTools/1.登录
    ✓ Token: xxx
=== RUN   TestAllMCPTools/2.设置Token
    ✓ 设置 Token 成功
...
    ✅ 所有 MCP 工具测试完成!
--- PASS: TestAllMCPTools (1.22s)
PASS
```

## 故障排查

**问题**: 连接超时  
**解决**: 检查网络连接和 URL 配置

**问题**: 401 错误  
**解决**: 检查账号密码是否正确

