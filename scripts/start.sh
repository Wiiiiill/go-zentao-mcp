#!/bin/bash

# Start Zentao MCP Server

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
echo "Starting Zentao MCP Server..."
echo "========================================"
echo ""
echo "Server config:"
echo "  URL: http://222.186.21.167:8083/api.php/v1"
echo "  Account: admin"
echo ""
echo "Server is running via stdio..."
echo "(Server will auto-login if credentials are set)"
echo ""

# Set environment variables
export ZENTAO_BASE_URL="http://your-zentao-server/api.php/v1"
export ZENTAO_ACCOUNT="admin"
export ZENTAO_PASSWORD="your-password"

# Start the server
./zentao-mcp-server.exe

