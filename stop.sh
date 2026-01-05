#!/bin/bash

# IM系统停止脚本
echo "停止IM系统服务..."

# 停止业务服务
echo "停止业务服务..."
business_pids=$(ps aux | grep './bin/business' | grep -v grep | awk '{print $2}')
for pid in $business_pids; do
    kill -9 $pid 2>/dev/null
    echo "已停止业务服务进程：$pid"
done

# 停止WebSocket服务
echo "停止WebSocket服务..."
websocket_pids=$(ps aux | grep './bin/websocket' | grep -v grep | awk '{print $2}')
for pid in $websocket_pids; do
    kill -9 $pid 2>/dev/null
    echo "已停止WebSocket服务进程：$pid"
done

echo "所有服务已停止！"
