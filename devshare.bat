@echo off
REM Load environment variables for DevShare CLI

REM Set server URL for local testing
set DEVSHARE_SERVER_URL=http://localhost:8080

REM Run the CLI with all passed arguments
devshare.exe %*
