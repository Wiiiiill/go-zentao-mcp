#!/bin/bash

# Build Zentao MCP Server

echo "========================================"
echo "Building Zentao MCP Server..."
echo "========================================"

go build -o zentao-mcp-server.exe .

if [ $? -ne 0 ]; then
    echo ""
    echo "Build failed!"
    exit 1
fi

echo ""
echo "========================================"
echo "Build successful!"
echo "========================================"
echo ""
echo "Executable: zentao-mcp-server.exe"
echo ""
echo "To run the server:"
echo "  - Directly: ./zentao-mcp-server.exe"
echo "  - With script: ./scripts/start.sh"
echo "  - With inspector: ./scripts/debug.sh"
echo ""

