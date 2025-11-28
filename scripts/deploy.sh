#!/bin/bash
# 禅道 MCP 服务器部署脚本

set -e

# ==================== 配置区 ====================
# 请根据实际情况修改以下配置

SERVER_USER="your-username"
SERVER_HOST="your-server.com"
SERVER_PORT="22"
REMOTE_DIR="/opt/zentao-mcp"

ZENTAO_BASE_URL="http://your-zentao-server/api.php/v1"
ZENTAO_ACCOUNT="admin"
ZENTAO_PASSWORD="your-password"

# ================================================

SERVER="$SERVER_USER@$SERVER_HOST"
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_step() {
    echo -e "${GREEN}[STEP]${NC} $1"
}

print_info() {
    echo -e "${YELLOW}[INFO]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查配置
check_config() {
    if [ "$SERVER_USER" = "your-username" ]; then
        print_error "请先修改脚本中的配置信息！"
        exit 1
    fi
}

# 检查本地文件
check_local() {
    print_step "检查本地文件..."
    
    if [ ! -f "main.go" ]; then
        print_error "main.go 不存在，请在项目根目录运行此脚本"
        exit 1
    fi
    
    print_info "✓ 本地文件检查通过"
}

# 构建服务器
build_server() {
    print_step "构建服务器..."
    
    go build -o zentao-mcp-server .
    
    if [ $? -eq 0 ]; then
        print_info "✓ 构建成功"
    else
        print_error "构建失败"
        exit 1
    fi
}

# 测试 SSH 连接
test_ssh() {
    print_step "测试 SSH 连接..."
    
    if ssh -p $SERVER_PORT -o ConnectTimeout=5 $SERVER "echo 'SSH OK'" > /dev/null 2>&1; then
        print_info "✓ SSH 连接正常"
    else
        print_error "SSH 连接失败，请检查服务器配置"
        exit 1
    fi
}

# 创建远程目录
create_remote_dir() {
    print_step "创建远程目录..."
    
    ssh -p $SERVER_PORT $SERVER "mkdir -p $REMOTE_DIR"
    print_info "✓ 远程目录已创建: $REMOTE_DIR"
}

# 上传文件
upload_files() {
    print_step "上传文件到服务器..."
    
    scp -P $SERVER_PORT zentao-mcp-server $SERVER:$REMOTE_DIR/
    
    if [ -f "config/mcp-config.example.json" ]; then
        scp -P $SERVER_PORT config/mcp-config.example.json $SERVER:$REMOTE_DIR/config.json
    fi
    
    print_info "✓ 文件上传完成"
}

# 配置服务器环境
configure_server() {
    print_step "配置服务器环境..."
    
    ssh -p $SERVER_PORT $SERVER << ENDSSH
cd $REMOTE_DIR

# 设置执行权限
chmod +x zentao-mcp-server

# 创建环境变量文件
cat > .env << 'EOF'
ZENTAO_BASE_URL=$ZENTAO_BASE_URL
ZENTAO_ACCOUNT=$ZENTAO_ACCOUNT
ZENTAO_PASSWORD=$ZENTAO_PASSWORD
EOF

chmod 600 .env

echo "✓ 服务器环境配置完成"
ENDSSH
    
    print_info "✓ 服务器配置完成"
}

# 测试部署
test_deployment() {
    print_step "测试部署..."
    
    print_info "尝试调用服务器..."
    
    result=$(ssh -p $SERVER_PORT $SERVER "cd $REMOTE_DIR && source .env && echo '{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{}}' | timeout 5 ./zentao-mcp-server 2>&1")
    
    if echo "$result" | grep -q "zentao_login"; then
        print_info "✓ 服务器响应正常"
        print_info "找到工具: zentao_login"
    else
        print_error "服务器响应异常"
        echo "$result"
        exit 1
    fi
}

# 生成客户端配置
generate_client_config() {
    print_step "生成客户端配置..."
    
    cat > mcp-client-config.json << EOF
{
  "mcpServers": {
    "zentao": {
      "command": "ssh",
      "args": [
        "-p", "$SERVER_PORT",
        "$SERVER",
        "cd $REMOTE_DIR && source .env && ./zentao-mcp-server"
      ]
    }
  }
}
EOF
    
    print_info "✓ 客户端配置已生成: mcp-client-config.json"
}

# 显示部署信息
show_deployment_info() {
    echo ""
    echo "=========================================="
    echo "  部署完成！"
    echo "=========================================="
    echo ""
    echo "服务器信息:"
    echo "  地址: $SERVER_HOST:$SERVER_PORT"
    echo "  目录: $REMOTE_DIR"
    echo ""
    echo "测试连接:"
    echo "  ssh -p $SERVER_PORT $SERVER \"cd $REMOTE_DIR && source .env && ./zentao-mcp-server\""
    echo ""
    echo "MCP 客户端配置已保存到: mcp-client-config.json"
    echo ""
    echo "将配置复制到您的 MCP 客户端配置文件中即可使用"
    echo ""
}

# 主函数
main() {
    echo "=========================================="
    echo "  禅道 MCP 服务器部署脚本"
    echo "=========================================="
    echo ""
    
    check_config
    check_local
    build_server
    test_ssh
    create_remote_dir
    upload_files
    configure_server
    test_deployment
    generate_client_config
    show_deployment_info
    
    print_info "✅ 全部完成！"
}

# 运行主函数
main "$@"

