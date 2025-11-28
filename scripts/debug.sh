#!/bin/bash

# MCP Inspector Debug Script

echo "========================================"
echo "Building Zentao MCP Server..."
echo "========================================"

# Build the server
go build -o zentao-mcp-server.exe .
if [ $? -ne 0 ]; then
    echo "Build failed!"
    exit 1
fi

echo ""
echo "========================================"
echo "Starting MCP Inspector..."
echo "========================================"
echo ""
echo "Server will start with config:"
echo "  URL: http://222.186.21.167:8083/api.php/v1"
echo "  Account: admin"
echo ""
echo "MCP Inspector will open in your browser."
echo "Press Ctrl+C to stop the server."
echo ""

# Set environment variables and start inspector
export ZENTAO_BASE_URL="http://your-zentao-server/api.php/v1"
export ZENTAO_ACCOUNT="admin"
export ZENTAO_PASSWORD="your-password"

npx @modelcontextprotocol/inspector ./zentao-mcp-server.exe

