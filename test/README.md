# 测试说明

## 快速运行

```bash
# 运行所有测试
go test ./test -v

# 运行单元测试
go test ./zentao -v

# 生成覆盖率
go test ./... -cover
```

## 测试配置

默认使用以下配置（来自 `config/mcp-config.example.json`）:
- URL: `http://your-zentao-server/api.php/v1`
- 账号: `your-account`
- 密码: `your-password`

## 测试内容

### test/all_test.go
覆盖所有 18 个 MCP 工具:
1. ✅ 登录获取Token
2. ✅ 设置Token
3. ✅ 获取用户列表
4. ✅ 获取单个用户
5. ✅ 获取项目集列表
6. ✅ 获取项目集详情
7. ✅ 获取产品列表
8. ✅ 获取产品详情
9. ✅ 获取产品需求列表
10. ✅ 获取产品Bug列表
11. ✅ 获取项目列表
12. ✅ 获取项目详情
13. ✅ 获取需求详情
14. ✅ 获取执行任务列表
15. ✅ 获取任务详情
16. ✅ 获取Bug详情
17. ✅ 并发测试
18. ✅ 错误处理测试

### zentao/client_test.go
单元测试，使用模拟服务器

