@echo off

rem IM系统编译脚本（Windows）
echo 开始编译IM系统...

rem 创建bin目录
if not exist "bin" mkdir bin

rem 编译业务服务
echo 编译业务服务...
go build -o bin/business.exe ./cmd/business
if %ERRORLEVEL% NEQ 0 (
    echo 业务服务编译失败！
    pause
    exit /b 1
)

rem 编译WebSocket服务
echo 编译WebSocket服务...
go build -o bin/websocket.exe ./cmd/websocket
if %ERRORLEVEL% NEQ 0 (
    echo WebSocket服务编译失败！
    pause
    exit /b 1
)

echo 编译成功！可执行文件已生成到bin目录。
echo 使用 start.bat 启动服务
pause
