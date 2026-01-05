@echo off

rem IM系统停止脚本（Windows）
echo 停止IM系统服务...

rem 停止业务服务
echo 停止业务服务...
taskkill /f /im business.exe >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo 已停止业务服务
) else (
    echo 业务服务未运行或停止失败
)

rem 停止WebSocket服务
echo 停止WebSocket服务...
taskkill /f /im websocket.exe >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo 已停止WebSocket服务
) else (
    echo WebSocket服务未运行或停止失败
)

echo 所有服务已停止！
pause
