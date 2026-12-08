@echo off
setlocal
set VERSION=%~1
if "%VERSION%"=="" set VERSION=dev

echo ========================================================
echo Building ToothTray-go for Windows (GUI subsystem)
echo Version: %VERSION%
echo ========================================================

where rsrc >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo Compiling Windows icon resources...
    rsrc -arch amd64 -ico ToothTray.ico -o rsrc_windows_amd64.syso
    rsrc -arch arm64 -ico ToothTray.ico -o rsrc_windows_arm64.syso
)

echo.
echo [1/2] Compiling Windows x64 (amd64)...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-H windowsgui -s -w -X main.version=%VERSION%" -o ToothTray-go.exe .
if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Failed to build x64 binary!
    exit /b 1
)

echo.
echo [2/2] Compiling Windows ARM64...
set GOOS=windows
set GOARCH=arm64
go build -ldflags="-H windowsgui -s -w -X main.version=%VERSION%" -o ToothTray-go-arm64.exe .
if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Failed to build ARM64 binary!
    exit /b 1
)

echo.
echo ========================================================
echo [OK] Both binaries built successfully!
echo   - ToothTray-go.exe        (x64 / amd64)
echo   - ToothTray-go-arm64.exe  (ARM64)
echo ========================================================
