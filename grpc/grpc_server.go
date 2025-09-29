package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"grpc_test/echo" // 替换为你的模块路径

	"google.golang.org/grpc"
)

type server struct {
	echo.UnimplementedEchoServiceServer
}

func (s *server) Echo(ctx context.Context, req *echo.EchoRequest) (*echo.EchoResponse, error) {
	return &echo.EchoResponse{
		Message:        "Echo: " + req.Message,
		ProcessedCount: req.Count + 1,
	}, nil
}

func (s *server) StreamEcho(stream echo.EchoService_StreamEchoServer) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			return err
		}

		resp := &echo.EchoResponse{
			Message:        "Stream Echo: " + req.Message,
			ProcessedCount: req.Count * 2,
		}

		if err := stream.Send(resp); err != nil {
			return err
		}
	}
}

func main() {
	lis, err := net.Listen("tcp", ":9091")
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer()
	echo.RegisterEchoServiceServer(s, &server{})

	fmt.Println("Starting gRPC server on :9091")
	if err := s.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
