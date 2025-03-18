package main

import (
	"context"

	pb "github.com/ashish19912009/go_grpc/proto"
)

func (s *helloServer) SayHello(ctx context.Context, req *pb.NoParam) (*pb.HelloResponse, error) {
	return &pb.HelloResponse{
		Message: "Hello Ashish",
	}, nil
}
