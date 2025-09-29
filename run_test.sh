#!/bin/bash

# Thrift vs gRPC 性能测试自动化脚本

set -e

echo "=== Thrift vs gRPC 性能测试自动化脚本 ==="
echo

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查端口是否被占用
check_port() {
    local port=$1
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null ; then
        echo -e "${RED}错误: 端口 $port 已被占用${NC}"
        echo "请先关闭占用该端口的程序，或使用以下命令："
        echo "lsof -ti:$port | xargs kill -9"
        exit 1
    fi
}

# 启动服务端
start_server() {
    local server_type=$1
    local port=$2
    local script_path=$3
    
    echo -e "${BLUE}启动 $server_type 服务端 (端口 $port)...${NC}"
    
    if [ "$server_type" = "Thrift" ]; then
        cd thrift
        go run thrift_server.go &
        local pid=$!
        echo $pid > ../thrift_server.pid
        cd ..
    else
        cd grpc
        go run grpc_server.go &
        local pid=$!
        echo $pid > ../grpc_server.pid
        cd ..
    fi
    
    # 等待服务端启动
    echo "等待服务端启动..."
    sleep 3
    
    # 检查服务端是否成功启动
    if ! lsof -Pi :$port -sTCP:LISTEN -t >/dev/null ; then
        echo -e "${RED}错误: $server_type 服务端启动失败${NC}"
        cleanup
        exit 1
    fi
    
    echo -e "${GREEN}$server_type 服务端启动成功${NC}"
}

# 清理函数
cleanup() {
    echo -e "${YELLOW}清理服务端进程...${NC}"
    
    if [ -f thrift_server.pid ]; then
        local pid=$(cat thrift_server.pid)
        if ps -p $pid > /dev/null 2>&1; then
            kill $pid
            echo "已停止 Thrift 服务端 (PID: $pid)"
        fi
        rm -f thrift_server.pid
    fi
    
    if [ -f grpc_server.pid ]; then
        local pid=$(cat grpc_server.pid)
        if ps -p $pid > /dev/null 2>&1; then
            kill $pid
            echo "已停止 gRPC 服务端 (PID: $pid)"
        fi
        rm -f grpc_server.pid
    fi
    
    # 强制清理端口
    lsof -ti:9090 | xargs kill -9 2>/dev/null || true
    lsof -ti:9091 | xargs kill -9 2>/dev/null || true
}

# 设置信号处理
trap cleanup EXIT INT TERM

# 主函数
main() {
    echo "检查端口占用情况..."
    check_port 9090
    check_port 9091
    
    echo -e "${GREEN}端口检查通过${NC}"
    echo
    
    # 启动服务端
    start_server "Thrift" 9090 "thrift/thrift_server.go"
    start_server "gRPC" 9091 "grpc/grpc_server.go"
    
    echo
    echo -e "${BLUE}开始运行性能测试...${NC}"
    echo
    
    # 运行基准测试
    go run benchmark.go
    
    echo
    echo -e "${GREEN}性能测试完成！${NC}"
    echo
    echo "测试结果已显示在上方。"
    echo "你可以："
    echo "1. 修改 benchmark.go 中的测试参数"
    echo "2. 调整测试场景"
    echo "3. 重新运行此脚本进行测试"
}

# 显示帮助信息
show_help() {
    echo "用法: $0 [选项]"
    echo
    echo "选项:"
    echo "  -h, --help     显示此帮助信息"
    echo "  --cleanup      仅清理服务端进程"
    echo
    echo "示例:"
    echo "  $0              # 运行完整的性能测试"
    echo "  $0 --cleanup    # 清理服务端进程"
}

# 解析命令行参数
case "${1:-}" in
    -h|--help)
        show_help
        exit 0
        ;;
    --cleanup)
        cleanup
        exit 0
        ;;
    "")
        main
        ;;
    *)
        echo "未知选项: $1"
        show_help
        exit 1
        ;;
esac
