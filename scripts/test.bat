@echo off
REM Zentao MCP Test Script

echo ========================================
echo Zentao MCP Tests
echo ========================================
echo.

REM Unit tests
echo [1/3] Running unit tests...
go test .\zentao -v
if errorlevel 1 (
    echo Unit tests failed!
    exit /b 1
)
echo.

REM Integration tests
echo [2/3] Running integration tests (all MCP tools)...
go test .\test -v -run TestAllMCPTools
if errorlevel 1 (
    echo Integration tests failed!
    exit /b 1
)
echo.

REM Coverage
echo [3/3] Generating coverage report...
go test .\... -coverprofile=coverage.out
go tool cover -func=coverage.out
echo.

echo ========================================
echo Tests completed! Check coverage.out
echo ========================================
