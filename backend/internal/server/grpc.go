package server

import (
	"net"

	v1 "github.com/antondeulia/c2-platform/backend/gen/v1"
	"github.com/antondeulia/c2-platform/backend/internal/robot"
	"github.com/antondeulia/c2-platform/backend/internal/ws"
	"google.golang.org/grpc"
)

func ListenAndServeGRPC(addr string, hub *ws.Hub, state *robot.State) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()

	robotServer := robot.NewService(hub, state)
	v1.RegisterRobotServiceServer(grpcServer, robotServer)

	return grpcServer.Serve(listener)
}
