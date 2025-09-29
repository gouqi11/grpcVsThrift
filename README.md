# Thrift vs gRPC 性能测试项目

这个项目用于比较 Apache Thrift 和 gRPC 在 Go 语言中的性能表现。

## 项目结构

```
thriftVSgo/
├── benchmark.go          # 主要的性能测试代码
├── thrift/              # Thrift 服务端
│   ├── thrift_server.go
│   ├── echo.thrift      # Thrift IDL 定义
│   └── gen-go/          # Thrift 生成的 Go 代码
└── grpc/                # gRPC 服务端
    ├── grpc_server.go
    ├── echo.proto       # Protocol Buffers 定义
    └── echo/            # gRPC 生成的 Go 代码
```

## 如何运行性能测试

### 方法一：使用自动化脚本（推荐）

**一键运行完整测试：**
```bash
./run_test.sh
```

这个脚本会自动：
- 检查端口占用情况
- 启动两个服务端
- 运行性能测试
- 清理服务端进程

**仅清理服务端进程：**
```bash
./run_test.sh --cleanup
```

**快速检查服务状态：**
```bash
./quick_test.sh
```

### 方法二：手动运行

**1. 启动服务端**

首先需要同时启动两个服务端：

**启动 Thrift 服务端（端口 9090）：**
```bash
cd thrift
go run thrift_server.go
```

**启动 gRPC 服务端（端口 9091）：**
```bash
cd grpc
go run grpc_server.go
```

**2. 运行基准测试**

在项目根目录运行基准测试：

```bash
go run benchmark.go
```

## 测试参数说明

当前测试包含多个场景：

### 测试场景
1. **小消息低并发**: 1,000 请求，10 并发，10 bytes 消息
2. **小消息高并发**: 10,000 请求，100 并发，10 bytes 消息  
3. **中等消息中等并发**: 5,000 请求，50 并发，1KB 消息
4. **大消息低并发**: 1,000 请求，10 并发，10KB 消息

### 测试指标
- **QPS (每秒查询数)**: 系统处理请求的吞吐量
- **平均延迟**: 单个请求的平均响应时间
- **P50/P95/P99 延迟**: 延迟百分位数
- **成功率**: 成功请求的百分比
- **错误数**: 失败的请求数量

## 自定义测试参数

你可以修改 `benchmark.go` 中的 `testScenarios` 来调整测试场景：

```go
testScenarios := []struct {
    name     string
    config   TestConfig
}{
    {
        name: "自定义场景",
        config: TestConfig{
            Requests:    5000,    // 请求数
            Concurrent:  50,      // 并发数
            MessageSize: 1024,   // 消息大小(bytes)
        },
    },
}
```

## 测试场景建议

### 1. 不同并发级别测试
- 低并发 (10-50)
- 中等并发 (100-500) 
- 高并发 (1000+)

### 2. 不同请求量测试
- 小批量 (1,000 请求)
- 中批量 (10,000 请求)
- 大批量 (100,000 请求)

### 3. 不同消息大小测试
- 小消息 (几个字节)
- 中等消息 (几KB)
- 大消息 (几MB)

## 注意事项

1. 确保两个服务端都在运行
2. 测试前关闭其他占用网络端口的程序
3. 多次运行测试以获得更准确的结果
4. 考虑网络延迟对结果的影响
5. 在生产环境测试时注意资源使用情况

## 故障排除

如果遇到连接错误：
1. 检查端口 9090 和 9091 是否被占用
2. 确认服务端是否正常启动
3. 检查防火墙设置
4. 验证模块路径是否正确
