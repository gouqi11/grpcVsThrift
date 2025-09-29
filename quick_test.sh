#!/bin/bash

# 快速测试脚本 - 验证 Thrift 和 gRPC 服务是否正常工作

echo "=== 快速服务测试 ==="

# 测试 Thrift 服务
echo "测试 Thrift 服务 (端口 9090)..."
if curl -s --connect-timeout 3 telnet://localhost:9090 >/dev/null 2>&1; then
    echo "✓ Thrift 服务正在运行"
else
    echo "✗ Thrift 服务未运行或无法连接"
fi

# 测试 gRPC 服务
echo "测试 gRPC 服务 (端口 9091)..."
if curl -s --connect-timeout 3 telnet://localhost:9091 >/dev/null 2>&1; then
    echo "✓ gRPC 服务正在运行"
else
    echo "✗ gRPC 服务未运行或无法连接"
fi

echo
echo "如果服务未运行，请先启动服务端："
echo "  cd thrift && go run thrift_server.go &"
echo "  cd grpc && go run grpc_server.go &"
echo
echo "然后运行性能测试："
echo "  ./run_test.sh"
