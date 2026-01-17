@echo off
REM DevShare CLI Installation Script for Windows

echo DevShare CLI Setup
echo ===================
echo.

REM Check Go
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Go is not installed. Please install Go 1.22+ from https://golang.org/dl/
    exit /b 1
)
echo Go installed

REM Install dependencies
echo.
echo Installing dependencies...
go mod download
echo Dependencies installed

REM Build CLI
echo.
echo Building CLI...
go build -o devshare.exe main.go
echo CLI built: devshare.exe

echo.
set /p INSTALL_GLOBAL="Install CLI globally? (y/n): "

if /i "%INSTALL_GLOBAL%"=="y" (
    echo Installing globally...
    go install
    echo CLI installed globally
    echo.
    echo You can now run 'devshare' from anywhere
) else (
    echo.
    echo CLI is available at: %CD%\devshare.exe
    echo.
    echo To use it:
    echo   devshare.exe login
    echo   devshare.exe share --project ID --ports "/:3000,/api:8000"
)

echo.
echo Setup complete!
echo.
echo Next steps:
echo 1. Sign up at https://devshare.dev
echo 2. Run: devshare login
echo 3. Create a project in the dashboard
echo 4. Run: devshare share --project ID --ports "/:3000,/api:8000"

pause
