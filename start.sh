#!/bin/bash

# PhD Job Platform 服务器启动/停止脚本

case "$1" in
    start)
        echo "=== 启动 PhD Job Platform ==="
        
        # 启动后端
        echo "启动后端服务..."
        cd backend
        nohup ./phd-job-platform > backend.log 2>&1 &
        echo "后端服务已启动，PID: $!"
        cd ..
        
        # 启动前端
        echo "启动前端服务..."
        cd frontend
        nohup npm start > frontend.log 2>&1 &
        echo "前端服务已启动，PID: $!"
        cd ..
        
        echo ""
        echo "服务启动完成！"
        echo "前端访问: http://localhost:3000"
        echo "后端API: http://localhost:8080"
        ;;
        
    stop)
        echo "=== 停止 PhD Job Platform ==="
        
        # 通过端口杀死进程
        lsof -ti:8080 | xargs kill -9 2>/dev/null && echo "后端服务已停止" || echo "后端服务未运行"
        lsof -ti:3000 | xargs kill -9 2>/dev/null && echo "前端服务已停止" || echo "前端服务未运行"
        ;;
        
    restart)
        echo "=== 重启 PhD Job Platform ==="
        $0 stop
        sleep 2
        $0 start
        ;;
        
    status)
        echo "=== 服务状态检查 ==="
        
        # 检查后端状态
        if lsof -i:8080 > /dev/null 2>&1; then
            echo "✅ 后端服务运行中 (端口8080)"
        else
            echo "❌ 后端服务未运行"
        fi
        
        # 检查前端状态
        if lsof -i:3000 > /dev/null 2>&1; then
            echo "✅ 前端服务运行中 (端口3000)"
        else
            echo "❌ 前端服务未运行"
        fi
        ;;
        
    logs)
        echo "=== 查看日志 ==="
        echo "后端日志:"
        tail -f backend/backend.log &
        echo "前端日志:"
        tail -f frontend/frontend.log &
        wait
        ;;
        
    *)
        echo "使用方法: $0 {start|stop|restart|status|logs}"
        echo ""
        echo "命令说明:"
        echo "  start   - 启动服务"
        echo "  stop    - 停止服务"
        echo "  restart - 重启服务"
        echo "  status  - 查看服务状态"
        echo "  logs    - 查看实时日志"
        exit 1
        ;;
esac