@echo off
REM Start Zentao MCP Server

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
echo Starting Zentao MCP Server...
echo ========================================
echo.
echo Server config:
echo   URL: http://222.186.21.167:8083/api.php/v1
echo   Account: admin
echo.
echo Server is running via stdio...
echo (Server will auto-login if credentials are set)
echo.

REM Set environment variables
set ZENTAO_BASE_URL=http://your-zentao-server/api.php/v1
set ZENTAO_ACCOUNT=admin
set ZENTAO_PASSWORD=your-password

REM Start the server
zentao-mcp-server.exe

