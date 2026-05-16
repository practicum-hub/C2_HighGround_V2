package robot

import (
	"context"
	"encoding/json"

	v1 "github.com/antondeulia/c2-platform/backend/gen/v1"
	"github.com/antondeulia/c2-platform/backend/internal/ws"
)

type Service struct {
	v1.UnimplementedRobotServiceServer

	hub   *ws.Hub
	state *State
}

func NewService(hub *ws.Hub, state *State) *Service {
	return &Service{
		hub:   hub,
		state: state,
	}
}

func (s *Service) RegisterRobot(
	ctx context.Context,
	req *v1.RegisterRobotRequest,
) (*v1.RegisterRobotResponse, error) {
	return &v1.RegisterRobotResponse{
		Status:  v1.RegisterRobotStatus_SUCCESS,
		Message: "Robot registered successfully",
	}, nil
}

func (s *Service) SendTelemetry(
	ctx context.Context,
	req *v1.SendTelemetryRequest,
) (*v1.SendTelemetryResponse, error) {
	pose := req.GetPose()

	s.state.Update(RobotState{
		RobotID:         req.GetRobotId(),
		TimestampUnixMs: req.GetTimestampUnixMs(),
		X:               pose.GetX(),
		Y:               pose.GetY(),
		Yaw:             pose.GetYaw(),
		FrameID:         pose.GetFrameId(),
	})

	event := map[string]any{
		"type": "robot.telemetry",
		"payload": map[string]any{
			"robot_id":          req.GetRobotId(),
			"timestamp_unix_ms": req.GetTimestampUnixMs(),
			"pose": map[string]any{
				"x":        pose.GetX(),
				"y":        pose.GetY(),
				"yaw":      pose.GetYaw(),
				"frame_id": pose.GetFrameId(),
			},
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}

	s.hub.Broadcast(ctx, data)

	return &v1.SendTelemetryResponse{
		Accepted: true,
	}, nil
}
