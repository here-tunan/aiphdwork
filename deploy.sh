#!/bin/bash

# 简单的PhD Job Platform部署脚本

set -e  # 遇到错误立即退出

echo "=== PhD Job Platform 简单部署脚本 ==="

# 1. 通过端口杀死现有进程
echo "1. 停止现有进程..."
# 杀死占用8080端口的进程（后端）
lsof -ti:8080 | xargs kill -9 2>/dev/null || echo "端口8080没有进程运行"
# 杀死占用3000端口的进程（前端）
lsof -ti:3000 | xargs kill -9 2>/dev/null || echo "端口3000没有进程运行"

# 2. 构建后端
echo "2. 构建后端..."
cd backend
go build -o phd-job-platform ./cmd/server
echo "后端构建完成"

# 3. 启动后端（后台运行）
echo "3. 启动后端服务..."
nohup ./phd-job-platform > backend.log 2>&1 &
echo "后端服务已启动，PID: $!"
cd ..

# 4. 构建和启动前端
echo "4. 构建和启动前端..."
cd frontend
npm install
npm run build
echo "前端构建完成"

# 5. 启动前端（后台运行）
echo "5. 启动前端服务..."
nohup npm start > frontend.log 2>&1 &
echo "前端服务已启动，PID: $!"
cd ..

echo ""
echo "=== 部署完成 ==="
echo "前端访问: http://localhost:3000"
echo "后端API: http://localhost:8080"
echo ""
echo "查看日志:"
echo "  后端日志: tail -f backend/backend.log"
echo "  前端日志: tail -f frontend/frontend.log"
echo ""
echo "停止服务:"
echo "  lsof -ti:8080 | xargs kill -9  # 停止后端"
echo "  lsof -ti:3000 | xargs kill -9  # 停止前端"