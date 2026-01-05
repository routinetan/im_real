#!/bin/bash

# IM系统启动脚本
echo "启动IM系统服务..."

# 创建日志目录
mkdir -p logs

# 启动业务服务
echo "启动业务服务..."
./bin/business > logs/business.log 2>&1 &
business_pid=$!
echo "业务服务已启动，PID: $business_pid"

# 启动WebSocket服务
echo "启动WebSocket服务..."
./bin/websocket > logs/websocket.log 2>&1 &
websocket_pid=$!
echo "WebSocket服务已启动，PID: $websocket_pid"

echo "所有服务已启动成功！"
echo "日志文件："
echo "  - 业务服务：logs/business.log"
echo "  - WebSocket服务：logs/websocket.log"
echo "使用 ./stop.sh 停止所有服务"
