package robot

import (
	"context"
	"encoding/json"
	"math"

	v1 "github.com/antondeulia/c2-platform/backend/gen/v1"
	"github.com/antondeulia/c2-platform/backend/internal/ws"
	"google.golang.org/grpc"
)

type Service struct {
	v1.UnimplementedRobotServiceServer

	hub      *ws.Hub
	state    *State
	commands *CommandRegistry
}

func NewService(hub *ws.Hub, state *State) *Service {
	return &Service{
		hub:      hub,
		state:    state,
		commands: NewCommandRegistry(),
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
	geo := req.GetGeoPosition()
	lidar := req.GetLidarScan()
	lidarRanges := make([]float64, 0, len(lidar.GetRanges()))
	for _, value := range lidar.GetRanges() {
		v := float64(value)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			lidarRanges = append(lidarRanges, -1)
			continue
		}
		lidarRanges = append(lidarRanges, v)
	}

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
			"geo": map[string]any{
				"latitude":  geo.GetLatitude(),
				"longitude": geo.GetLongitude(),
				"altitude":  geo.GetAltitude(),
				"valid":     geo.GetValid(),
			},
			"lidar_scan": map[string]any{
				"frame_id":        lidar.GetFrameId(),
				"angle_min":       lidar.GetAngleMin(),
				"angle_increment": lidar.GetAngleIncrement(),
				"range_min":       lidar.GetRangeMin(),
				"range_max":       lidar.GetRangeMax(),
				"ranges":          lidarRanges,
				"stamp_unix_ms":   lidar.GetStampUnixMs(),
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

func (s *Service) CommandStream(
	req *v1.CommandStreamRequest,
	stream grpc.ServerStreamingServer[v1.RobotCommand],
) error {
	robotID := req.GetRobotId()

	ch := s.commands.Register(robotID)
	defer s.commands.Unregister(robotID)

	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()

		case cmd := <-ch:
			if err := stream.Send(cmd); err != nil {
				return err
			}
		}
	}
}

func (s *Service) SendCommand(robotID string, cmd *v1.RobotCommand) bool {
	return s.commands.Send(robotID, cmd)
}
