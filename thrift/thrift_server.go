package main

import (
	"context"
	"fmt"
	"log"

	"thrift_test/gen-go/echo" // 替换为你的模块路径

	"github.com/apache/thrift/lib/go/thrift"
)

type echoHandler struct{}

func (e *echoHandler) Echo(ctx context.Context, req *echo.EchoRequest) (*echo.EchoResponse, error) {
	return &echo.EchoResponse{
		Message:        "Echo: " + req.Message,
		ProcessedCount: req.Count + 1,
	}, nil
}

func (e *echoHandler) StreamEcho(ctx context.Context, req *echo.EchoRequest) (*echo.EchoResponse, error) {
	return &echo.EchoResponse{
		Message:        "Stream Echo: " + req.Message,
		ProcessedCount: req.Count * 2,
	}, nil
}

func main() {
	transport, err := thrift.NewTServerSocket(":9090")
	if err != nil {
		log.Fatal(err)
	}

	processor := echo.NewEchoServiceProcessor(&echoHandler{})
	server := thrift.NewTSimpleServer4(
		processor,
		transport,
		thrift.NewTBufferedTransportFactory(8192),
		thrift.NewTBinaryProtocolFactoryDefault(),
	)

	fmt.Println("Starting Thrift server on :9090")
	if err := server.Serve(); err != nil {
		log.Fatal(err)
	}
}
