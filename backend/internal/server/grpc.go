package server

import (
	"net"

	v1 "github.com/antondeulia/c2-platform/backend/gen/v1"
	"github.com/antondeulia/c2-platform/backend/internal/robot"
	"google.golang.org/grpc"
)

func ListenAndServeGRPC(addr string, robotServer *robot.Service) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()

	v1.RegisterRobotServiceServer(grpcServer, robotServer)

	return grpcServer.Serve(listener)
}
