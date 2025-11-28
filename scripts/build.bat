@echo off
REM Build Zentao MCP Server

echo ========================================
echo Building Zentao MCP Server...
echo ========================================

go build -o zentao-mcp-server.exe .

if errorlevel 1 (
    echo.
    echo Build failed!
    exit /b 1
)

echo.
echo ========================================
echo Build successful!
echo ========================================
echo.
echo Executable: zentao-mcp-server.exe
echo.
echo To run the server:
echo   - Directly: zentao-mcp-server.exe
echo   - With script: scripts\start.bat
echo   - With inspector: scripts\debug.bat
echo.

