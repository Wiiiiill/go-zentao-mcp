@echo off
REM MCP Inspector Debug Script

echo ========================================
echo Building Zentao MCP Server...
echo ========================================

REM Build the server
go build -o zentao-mcp-server.exe .
if errorlevel 1 (
    echo Build failed!
    exit /b 1
)

echo.
echo ========================================
echo Starting MCP Inspector...
echo ========================================
echo.
echo Server will start with config:
echo   URL: http://222.186.21.167:8083/api.php/v1
echo   Account: admin
echo.
echo MCP Inspector will open in your browser.
echo Press Ctrl+C to stop the server.
echo.

REM Set environment variables and start inspector
set ZENTAO_BASE_URL=http://your-zentao-server/api.php/v1
set ZENTAO_ACCOUNT=admin
set ZENTAO_PASSWORD=your-password

npx @modelcontextprotocol/inspector zentao-mcp-server.exe

