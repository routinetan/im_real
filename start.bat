@echo off

rem IM系统启动脚本（Windows）
echo 启动IM系统服务...

rem 创建日志目录
if not exist "logs" mkdir logs

rem 启动业务服务
echo 启动业务服务...
start "Business Service" /min bin/business.exe > logs/business.log 2>&1
echo 业务服务已启动，日志文件：logs/business.log

rem 启动WebSocket服务
echo 启动WebSocket服务...
start "WebSocket Service" /min bin/websocket.exe > logs/websocket.log 2>&1
echo WebSocket服务已启动，日志文件：logs/websocket.log

echo 所有服务已启动成功！
echo 日志文件：
echo   - 业务服务：logs/business.log
echo   - WebSocket服务：logs/websocket.log
echo 使用 stop.bat 停止所有服务
pause
