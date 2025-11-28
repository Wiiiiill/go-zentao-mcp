# 禅道 MCP 服务器部署指南

## MCP 协议说明

MCP (Model Context Protocol) 通过 **stdio (标准输入/输出)** 进行通信，这意味着：

- ✅ **本地部署**: 天然支持，MCP 客户端直接启动服务器进程
- ⚠️ **远程部署**: 需要额外配置，因为 stdio 是本地通信机制

---

## 部署方案对比

### 方案 1: SSH 隧道部署 (推荐)

**适用场景**: 服务器有 SSH 访问权限

**优点**:
- ✅ 简单安全，利用 SSH 加密
- ✅ 无需修改代码
- ✅ 利用 SSH 的认证机制
- ✅ 最符合 MCP 设计理念

**缺点**:
- ⚠️ 需要 SSH 访问权限
- ⚠️ 每次连接需要 SSH 认证

---

### 方案 2: HTTP/WebSocket 包装

**适用场景**: 需要通过 HTTP/HTTPS 访问

**优点**:
- ✅ 可以通过防火墙
- ✅ 支持负载均衡
- ✅ 便于监控和日志

**缺点**:
- ❌ 需要修改代码
- ❌ 需要处理认证和安全
- ❌ 与 MCP 标准不兼容

---

### 方案 3: Docker 容器 + SSH

**适用场景**: 使用容器化部署

**优点**:
- ✅ 环境一致性
- ✅ 易于扩展
- ✅ 便于管理

**缺点**:
- ⚠️ 需要 Docker 环境
- ⚠️ 配置相对复杂

---

## 🎯 推荐方案：SSH 隧道部署

### 步骤 1: 服务器准备

#### 1.1 上传服务器文件

```bash
# 在本地构建
go build -o zentao-mcp-server .

# 上传到服务器
scp zentao-mcp-server user@your-server:/opt/zentao-mcp/
scp config/mcp-config.example.json user@your-server:/opt/zentao-mcp/config.json
```

#### 1.2 配置服务器环境

```bash
# SSH 连接到服务器
ssh user@your-server

# 创建目录
mkdir -p /opt/zentao-mcp
cd /opt/zentao-mcp

# 设置权限
chmod +x zentao-mcp-server

# 配置环境变量
cat > .env << 'EOF'
ZENTAO_BASE_URL=http://your-zentao-server/api.php/v1
ZENTAO_ACCOUNT=admin
ZENTAO_PASSWORD=your-password
EOF

# 加载环境变量
source .env
```

---

### 步骤 2: 配置 SSH 访问

#### 2.1 设置 SSH 密钥认证

```bash
# 在本地生成 SSH 密钥（如果还没有）
ssh-keygen -t ed25519 -C "zentao-mcp"

# 复制公钥到服务器
ssh-copy-id user@your-server
```

#### 2.2 配置 SSH Config

在本地创建或编辑 `~/.ssh/config`:

```bash
# Windows: C:\Users\YourName\.ssh\config
# Linux/Mac: ~/.ssh/config

Host zentao-mcp
    HostName your-server.com
    User your-username
    Port 22
    IdentityFile ~/.ssh/id_ed25519
    ServerAliveInterval 60
    ServerAliveCountMax 3
```

---

### 步骤 3: MCP 客户端配置

#### 3.1 Cursor/Claude Desktop 配置

编辑 MCP 配置文件:

**Windows**: `%APPDATA%\Cursor\User\globalStorage\mcp\mcp-settings.json`  
**macOS**: `~/Library/Application Support/Cursor/User/globalStorage/mcp/mcp-settings.json`  
**Linux**: `~/.config/Cursor/User/globalStorage/mcp/mcp-settings.json`

```json
{
  "mcpServers": {
    "zentao": {
      "command": "ssh",
      "args": [
        "zentao-mcp",
        "cd /opt/zentao-mcp && source .env && ./zentao-mcp-server"
      ]
    }
  }
}
```

#### 3.2 或使用包装脚本（推荐）

创建本地脚本 `scripts/remote.sh`:

```bash
#!/bin/bash
ssh zentao-mcp "cd /opt/zentao-mcp && source .env && ./zentao-mcp-server"
```

Windows 版本 `scripts/remote.bat`:

```batch
@echo off
ssh zentao-mcp "cd /opt/zentao-mcp && source .env && ./zentao-mcp-server"
```

MCP 配置:

```json
{
  "mcpServers": {
    "zentao": {
      "command": "bash",
      "args": ["scripts/remote.sh"]
    }
  }
}
```

---

### 步骤 4: 测试连接

```bash
# 测试 SSH 连接
ssh zentao-mcp

# 测试服务器运行
ssh zentao-mcp "cd /opt/zentao-mcp && source .env && ./zentao-mcp-server" <<< '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

---

## 🐳 方案 2: Docker 部署

### 创建 Dockerfile

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go build -o zentao-mcp-server .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/zentao-mcp-server .

ENV ZENTAO_BASE_URL=""
ENV ZENTAO_ACCOUNT=""
ENV ZENTAO_PASSWORD=""

CMD ["./zentao-mcp-server"]
```

### Docker Compose

```yaml
version: '3.8'

services:
  zentao-mcp:
    build: .
    container_name: zentao-mcp-server
    environment:
      - ZENTAO_BASE_URL=http://your-zentao-server/api.php/v1
      - ZENTAO_ACCOUNT=admin
      - ZENTAO_PASSWORD=your-password
    restart: unless-stopped
    stdin_open: true
    tty: true
```

### 部署步骤

```bash
# 构建镜像
docker build -t zentao-mcp-server .

# 运行容器
docker-compose up -d

# 通过 SSH 访问容器
docker exec -it zentao-mcp-server /app/zentao-mcp-server
```

---

## 🔒 安全建议

### 1. 认证安全

```bash
# 使用环境变量，不要硬编码密码
export ZENTAO_PASSWORD="$(cat /secure/path/password.txt)"

# 或使用密钥管理服务
# AWS Secrets Manager, Azure Key Vault, etc.
```

### 2. SSH 安全

```bash
# 禁用密码登录，只允许密钥
# 编辑 /etc/ssh/sshd_config
PasswordAuthentication no
PubkeyAuthentication yes

# 修改默认端口
Port 2222

# 限制用户
AllowUsers zentao-mcp-user
```

### 3. 网络安全

```bash
# 使用防火墙限制访问
ufw allow from your-ip-address to any port 22

# 使用 VPN
# 通过 VPN 连接后再访问服务器
```

### 4. 日志审计

```bash
# 记录所有 MCP 请求
./zentao-mcp-server 2>&1 | tee -a /var/log/zentao-mcp.log

# 定期检查日志
tail -f /var/log/zentao-mcp.log
```

---

## 📊 性能优化

### 1. 持久连接

保持 SSH 连接活跃:

```bash
# ~/.ssh/config
Host zentao-mcp
    ControlMaster auto
    ControlPath ~/.ssh/control-%r@%h:%p
    ControlPersist 10m
```

### 2. 缓存策略

考虑在服务器端添加缓存:

```bash
# 使用 Redis 缓存频繁请求的数据
# 需要修改代码实现
```

### 3. 负载均衡

如果需要高可用:

```bash
# 部署多个实例
# 使用 Nginx 或 HAProxy 负载均衡
```

---

## 🔧 故障排查

### 问题 1: SSH 连接超时

```bash
# 检查 SSH 服务
sudo systemctl status sshd

# 检查防火墙
sudo ufw status

# 测试连接
ssh -vvv user@your-server
```

### 问题 2: 环境变量未加载

```bash
# 确保在 SSH 命令中加载环境变量
ssh user@server "bash -l -c 'cd /opt/zentao-mcp && source .env && ./zentao-mcp-server'"
```

### 问题 3: 权限问题

```bash
# 检查文件权限
ls -la /opt/zentao-mcp/zentao-mcp-server

# 设置正确的权限
chmod +x /opt/zentao-mcp/zentao-mcp-server
```

---

## 📝 部署检查清单

### 服务器端
- [ ] 上传可执行文件
- [ ] 配置环境变量
- [ ] 设置文件权限
- [ ] 测试禅道 API 连接
- [ ] 配置防火墙规则
- [ ] 设置日志记录

### 客户端
- [ ] 配置 SSH 密钥
- [ ] 更新 SSH config
- [ ] 配置 MCP 客户端
- [ ] 测试 SSH 连接
- [ ] 测试 MCP 工具调用

### 安全
- [ ] 禁用密码登录
- [ ] 配置密钥认证
- [ ] 限制 IP 访问
- [ ] 启用审计日志
- [ ] 定期更新系统

---

## 🚀 快速部署脚本

### deploy.sh

```bash
#!/bin/bash
set -e

# 配置
SERVER="user@your-server"
REMOTE_DIR="/opt/zentao-mcp"

echo "📦 构建服务器..."
go build -o zentao-mcp-server .

echo "📤 上传文件..."
ssh $SERVER "mkdir -p $REMOTE_DIR"
scp zentao-mcp-server $SERVER:$REMOTE_DIR/
scp config/mcp-config.example.json $SERVER:$REMOTE_DIR/config.json

echo "⚙️ 配置服务器..."
ssh $SERVER << 'ENDSSH'
cd /opt/zentao-mcp
chmod +x zentao-mcp-server

# 创建环境变量文件
cat > .env << 'EOF'
ZENTAO_BASE_URL=http://your-zentao-server/api.php/v1
ZENTAO_ACCOUNT=admin
ZENTAO_PASSWORD=your-password
EOF

echo "✅ 部署完成！"
ENDSSH

echo "🧪 测试连接..."
ssh $SERVER "cd $REMOTE_DIR && source .env && echo '{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{}}' | ./zentao-mcp-server" | head -5

echo "✅ 全部完成！"
```

---

## 📚 相关资源

- [MCP 官方文档](https://modelcontextprotocol.io/)
- [SSH 隧道指南](https://www.ssh.com/academy/ssh/tunneling)
- [Docker 部署最佳实践](https://docs.docker.com/develop/dev-best-practices/)

---

## 💡 总结

### 推荐方案

**本地开发**: 直接运行  
**小型部署**: SSH 隧道  
**生产环境**: Docker + SSH  
**大规模部署**: 考虑开发 HTTP API 包装

### 关键点

1. ✅ MCP 本质是 stdio 通信
2. ✅ SSH 是最简单的远程方案
3. ✅ 安全性优先考虑
4. ✅ 保持连接稳定性

---

有问题随时问！

