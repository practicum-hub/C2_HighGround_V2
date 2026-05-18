package robot

import (
	"sync"
)

type State struct {
	mu     sync.Mutex
	robots map[string]RobotState
}

type RobotState struct {
	RobotID         string
	TimestampUnixMs int64
	X               float64
	Y               float64
	Yaw             float64
	FrameID         string

	GeoPosition GeoPosition
}

type GeoPosition struct {
	Latitude  float64
	Longitude float64
	Altitude  float64
	valid     bool
}

func NewState() *State {
	return &State{
		robots: make(map[string](RobotState)),
	}
}

func (s *State) Update(state RobotState) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.robots[state.RobotID] = state

}
