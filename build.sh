#!/bin/bash

# IM系统编译脚本
echo "开始编译IM系统..."

# 编译业务服务
echo "编译业务服务..."
go build -o bin/business ./cmd/business
if [ $? -ne 0 ]; then
    echo "业务服务编译失败！"
    exit 1
fi

# 编译WebSocket服务
echo "编译WebSocket服务..."
go build -o bin/websocket ./cmd/websocket
if [ $? -ne 0 ]; then
    echo "WebSocket服务编译失败！"
    exit 1
fi

echo "编译成功！可执行文件已生成到bin目录。"
echo "使用 ./start.sh 启动服务"
