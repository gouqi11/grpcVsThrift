package main

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	grpcEcho "grpc/echo"
	thriftEcho "thrift/gen-go/echo"

	"github.com/apache/thrift/lib/go/thrift"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type BenchmarkResult struct {
	Protocol    string
	TotalTime   time.Duration
	Requests    int
	QPS         float64
	AvgLatency  time.Duration
	MinLatency  time.Duration
	MaxLatency  time.Duration
	P50Latency  time.Duration
	P95Latency  time.Duration
	P99Latency  time.Duration
	ErrorCount  int
	SuccessRate float64
}

type TestConfig struct {
	Requests    int
	Concurrent  int
	MessageSize int
}

// EchoCaller 抽象协议客户端，便于复用通用压测逻辑
type EchoCaller interface {
	Call(ctx context.Context, message string, count int32) error
}

// gRPC 实现
type grpcCaller struct {
	client grpcEcho.EchoServiceClient
}

func (c *grpcCaller) Call(ctx context.Context, message string, count int32) error {
	_, err := c.client.Echo(ctx, &grpcEcho.EchoRequest{Message: message, Count: count})
	return err
}

// Thrift 实现
type thriftCaller struct {
	client *thriftEcho.EchoServiceClient
}

func (c *thriftCaller) Call(ctx context.Context, message string, count int32) error {
	_, err := c.client.Echo(ctx, &thriftEcho.EchoRequest{Message: message, Count: count})
	return err
}

// 通用压测执行器：为每个并发度创建一个独立连接，并在池中复用
func runBenchmark(
	protocol string,
	config TestConfig,
	newClient func() (EchoCaller, func(), error), // returns caller, close, err
) *BenchmarkResult {
	start := time.Now()

	// 构建客户端池（大小 = 并发数），每个池元素拥有独立连接
	type pooled struct {
		EchoCaller
		close func()
	}

	pool := make(chan pooled, config.Concurrent)

	// 创建并填充池
	for i := 0; i < config.Concurrent; i++ {
		caller, closer, err := newClient()
		if err != nil {
			log.Printf("%s: create client failed: %v", protocol, err)
			// 降级：减少有效并发
			continue
		}
		pool <- pooled{EchoCaller: caller, close: closer}
	}

	if len(pool) == 0 {
		log.Printf("%s: no clients available, aborting", protocol)
		return &BenchmarkResult{Protocol: protocol}
	}

	results := make(chan time.Duration, config.Requests)
	errors := make(chan bool, config.Requests)

	testMessage := generateTestMessage(config.MessageSize)

	var wg sync.WaitGroup
	wg.Add(config.Requests)

	for i := 0; i < config.Requests; i++ {
		idx := i
		go func() {
			defer wg.Done()
			// 从池中借一个客户端
			p := <-pool
			defer func() { pool <- p }()

			reqStart := time.Now()
			if err := p.Call(context.Background(), testMessage, int32(idx)); err != nil {
				log.Printf("%s request failed: %v", protocol, err)
				errors <- true
				return
			}
			results <- time.Since(reqStart)
		}()
	}

	wg.Wait()
	totalTime := time.Since(start)

	// 关闭池中所有连接
	closeCount := len(pool)
	for i := 0; i < closeCount; i++ {
		p := <-pool
		if p.close != nil {
			p.close()
		}
	}

	// 收集结果
	var latencies []time.Duration
	errorCount := 0
	for i := 0; i < config.Requests; i++ {
		select {
		case l := <-results:
			latencies = append(latencies, l)
		case <-errors:
			errorCount++
		default:
			// 没有更多的结果
		}
	}

	return calculateStats(protocol, latencies, totalTime, config.Requests, errorCount)
}

func benchmarkThrift(config TestConfig) *BenchmarkResult {
	return runBenchmark("Thrift", config, func() (EchoCaller, func(), error) {
		transport, err := thrift.NewTSocket("localhost:9090")
		if err != nil {
			return nil, nil, err
		}
		buffered := thrift.NewTBufferedTransport(transport, 8192)
		if err := buffered.Open(); err != nil {
			return nil, nil, err
		}
		protocolFactory := thrift.NewTBinaryProtocolFactoryDefault()
		client := thriftEcho.NewEchoServiceClientFactory(buffered, protocolFactory)
		caller := &thriftCaller{client: client}
		closer := func() { _ = buffered.Close() }
		return caller, closer, nil
	})
}

func benchmarkGRPC(config TestConfig) *BenchmarkResult {
	return runBenchmark("gRPC", config, func() (EchoCaller, func(), error) {
		conn, err := grpc.Dial("localhost:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return nil, nil, err
		}
		client := grpcEcho.NewEchoServiceClient(conn)
		caller := &grpcCaller{client: client}
		closer := func() { _ = conn.Close() }
		return caller, closer, nil
	})
}

// 生成测试消息
func generateTestMessage(size int) string {
	if size <= 0 {
		return "Hello World"
	}

	message := make([]byte, size)
	for i := range message {
		message[i] = byte('A' + (i % 26))
	}
	return string(message)
}

// 计算统计信息
func calculateStats(protocol string, latencies []time.Duration, totalTime time.Duration, totalRequests int, errorCount int) *BenchmarkResult {
	if len(latencies) == 0 {
		return &BenchmarkResult{
			Protocol:    protocol,
			TotalTime:   totalTime,
			Requests:    totalRequests,
			QPS:         0,
			ErrorCount:  errorCount,
			SuccessRate: 0,
		}
	}

	// 排序延迟数据
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	// 计算基本统计
	var totalLatency time.Duration
	for _, latency := range latencies {
		totalLatency += latency
	}

	avgLatency := totalLatency / time.Duration(len(latencies))
	minLatency := latencies[0]
	maxLatency := latencies[len(latencies)-1]

	// 计算百分位数
	p50Index := int(float64(len(latencies)) * 0.5)
	p95Index := int(float64(len(latencies)) * 0.95)
	p99Index := int(float64(len(latencies)) * 0.99)

	p50Latency := latencies[p50Index]
	p95Latency := latencies[p95Index]
	p99Latency := latencies[p99Index]

	successCount := len(latencies)
	successRate := float64(successCount) / float64(totalRequests) * 100

	return &BenchmarkResult{
		Protocol:    protocol,
		TotalTime:   totalTime,
		Requests:    totalRequests,
		QPS:         float64(successCount) / totalTime.Seconds(),
		AvgLatency:  avgLatency,
		MinLatency:  minLatency,
		MaxLatency:  maxLatency,
		P50Latency:  p50Latency,
		P95Latency:  p95Latency,
		P99Latency:  p99Latency,
		ErrorCount:  errorCount,
		SuccessRate: successRate,
	}
}

func main() {
	// 定义测试场景
	testScenarios := []struct {
		name   string
		config TestConfig
	}{
		{
			name: "小消息低并发",
			config: TestConfig{
				Requests:    1000,
				Concurrent:  10,
				MessageSize: 10,
			},
		},
		{
			name: "小消息高并发",
			config: TestConfig{
				Requests:    10000,
				Concurrent:  100,
				MessageSize: 10,
			},
		},
		{
			name: "中等消息中等并发",
			config: TestConfig{
				Requests:    5000,
				Concurrent:  50,
				MessageSize: 1024,
			},
		},
		{
			name: "大消息低并发",
			config: TestConfig{
				Requests:    1000,
				Concurrent:  10,
				MessageSize: 10240,
			},
		},
	}

	fmt.Println("=== Thrift vs gRPC 性能测试 ===\n")

	for _, scenario := range testScenarios {
		fmt.Printf("测试场景: %s\n", scenario.name)
		fmt.Printf("请求数: %d, 并发数: %d, 消息大小: %d bytes\n\n",
			scenario.config.Requests, scenario.config.Concurrent, scenario.config.MessageSize)

		// 预热
		fmt.Println("预热中...")
		warmup := func(protocol string, config TestConfig, warmupRounds int) {
			for i := 0; i < warmupRounds; i++ {
				if protocol == "thrift" {
					benchmarkThrift(config)
				} else {
					benchmarkGRPC(config)
				}
			}
		}
		warmupConfig := TestConfig{
			Requests:    100,
			Concurrent:  10,
			MessageSize: scenario.config.MessageSize,
		}
		warmup("thrift", warmupConfig, 3)
		warmup("grpc", warmupConfig, 3)

		// 测试 Thrift
		fmt.Println("测试 Thrift...")
		thriftResult := benchmarkThrift(scenario.config)

		// 测试 gRPC
		fmt.Println("测试 gRPC...")
		grpcResult := benchmarkGRPC(scenario.config)

		// 输出结果
		fmt.Println("\n=== 测试结果 ===")
		printResult(thriftResult)
		printResult(grpcResult)

		// 比较结果
		fmt.Println("\n=== 性能比较 ===")
		if thriftResult.QPS > 0 && grpcResult.QPS > 0 {
			qpsRatio := grpcResult.QPS / thriftResult.QPS
			latencyRatio := float64(thriftResult.AvgLatency) / float64(grpcResult.AvgLatency)

			if qpsRatio > 1 {
				fmt.Printf("gRPC QPS 比 Thrift 快 %.2fx\n", qpsRatio)
			} else {
				fmt.Printf("Thrift QPS 比 gRPC 快 %.2fx\n", 1/qpsRatio)
			}

			if latencyRatio > 1 {
				fmt.Printf("gRPC 延迟比 Thrift 低 %.2fx\n", latencyRatio)
			} else {
				fmt.Printf("Thrift 延迟比 gRPC 低 %.2fx\n", 1/latencyRatio)
			}
		}

		fmt.Println("\n" + strings.Repeat("=", 60) + "\n")
	}
}

func printResult(result *BenchmarkResult) {
	fmt.Printf("\n%s:\n", result.Protocol)
	fmt.Printf("  总耗时: %v\n", result.TotalTime)
	fmt.Printf("  请求数: %d\n", result.Requests)
	fmt.Printf("  成功数: %d\n", result.Requests-result.ErrorCount)
	fmt.Printf("  错误数: %d\n", result.ErrorCount)
	fmt.Printf("  成功率: %.2f%%\n", result.SuccessRate)
	fmt.Printf("  QPS: %.2f\n", result.QPS)
	fmt.Printf("  平均延迟: %v\n", result.AvgLatency)
	fmt.Printf("  最小延迟: %v\n", result.MinLatency)
	fmt.Printf("  最大延迟: %v\n", result.MaxLatency)
	fmt.Printf("  P50延迟: %v\n", result.P50Latency)
	fmt.Printf("  P95延迟: %v\n", result.P95Latency)
	fmt.Printf("  P99延迟: %v\n", result.P99Latency)
}
