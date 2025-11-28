@echo off
REM 禅道 MCP 服务器部署脚本 (Windows)

echo ==========================================
echo   禅道 MCP 服务器部署脚本
echo ==========================================
echo.

REM ==================== 配置区 ====================
REM 请根据实际情况修改以下配置

set SERVER_USER=your-username
set SERVER_HOST=your-server.com
set SERVER_PORT=22
set REMOTE_DIR=/opt/zentao-mcp

set ZENTAO_BASE_URL=http://your-zentao-server/api.php/v1
set ZENTAO_ACCOUNT=admin
set ZENTAO_PASSWORD=your-password

REM ================================================

set SERVER=%SERVER_USER%@%SERVER_HOST%

REM 检查配置
if "%SERVER_USER%"=="your-username" (
    echo [ERROR] 请先修改脚本中的配置信息！
    exit /b 1
)

REM 检查本地文件
echo [STEP] 检查本地文件...
if not exist "main.go" (
    echo [ERROR] main.go 不存在，请在项目根目录运行此脚本
    exit /b 1
)
echo [INFO] 本地文件检查通过
echo.

REM 构建服务器
echo [STEP] 构建服务器...
go build -o zentao-mcp-server.exe .
if errorlevel 1 (
    echo [ERROR] 构建失败
    exit /b 1
)
echo [INFO] 构建成功
echo.

REM 测试 SSH 连接
echo [STEP] 测试 SSH 连接...
ssh -p %SERVER_PORT% %SERVER% "echo SSH OK" >nul 2>&1
if errorlevel 1 (
    echo [ERROR] SSH 连接失败，请检查服务器配置
    exit /b 1
)
echo [INFO] SSH 连接正常
echo.

REM 创建远程目录
echo [STEP] 创建远程目录...
ssh -p %SERVER_PORT% %SERVER% "mkdir -p %REMOTE_DIR%"
echo [INFO] 远程目录已创建: %REMOTE_DIR%
echo.

REM 上传文件
echo [STEP] 上传文件到服务器...
scp -P %SERVER_PORT% zentao-mcp-server.exe %SERVER%:%REMOTE_DIR%/zentao-mcp-server
if exist "config\mcp-config.example.json" (
    scp -P %SERVER_PORT% config\mcp-config.example.json %SERVER%:%REMOTE_DIR%/config.json
)
echo [INFO] 文件上传完成
echo.

REM 配置服务器环境
echo [STEP] 配置服务器环境...
ssh -p %SERVER_PORT% %SERVER% "cd %REMOTE_DIR% && chmod +x zentao-mcp-server && cat > .env << 'EOF'^

ZENTAO_BASE_URL=%ZENTAO_BASE_URL%^

ZENTAO_ACCOUNT=%ZENTAO_ACCOUNT%^

ZENTAO_PASSWORD=%ZENTAO_PASSWORD%^

EOF^

chmod 600 .env"
echo [INFO] 服务器配置完成
echo.

REM 测试部署
echo [STEP] 测试部署...
echo [INFO] 尝试调用服务器...
ssh -p %SERVER_PORT% %SERVER% "cd %REMOTE_DIR% && source .env && echo '{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{}}' | timeout 5 ./zentao-mcp-server" | findstr "zentao_login" >nul
if errorlevel 1 (
    echo [ERROR] 服务器响应异常
    exit /b 1
)
echo [INFO] 服务器响应正常
echo.

REM 生成客户端配置
echo [STEP] 生成客户端配置...
(
echo {
echo   "mcpServers": {
echo     "zentao": {
echo       "command": "ssh",
echo       "args": [
echo         "-p", "%SERVER_PORT%",
echo         "%SERVER%",
echo         "cd %REMOTE_DIR% && source .env && ./zentao-mcp-server"
echo       ]
echo     }
echo   }
echo }
) > mcp-client-config.json
echo [INFO] 客户端配置已生成: mcp-client-config.json
echo.

REM 显示部署信息
echo ==========================================
echo   部署完成！
echo ==========================================
echo.
echo 服务器信息:
echo   地址: %SERVER_HOST%:%SERVER_PORT%
echo   目录: %REMOTE_DIR%
echo.
echo 测试连接:
echo   ssh -p %SERVER_PORT% %SERVER% "cd %REMOTE_DIR% && source .env && ./zentao-mcp-server"
echo.
echo MCP 客户端配置已保存到: mcp-client-config.json
echo.
echo 将配置复制到您的 MCP 客户端配置文件中即可使用
echo.
echo ==========================================

echo [INFO] 全部完成！

