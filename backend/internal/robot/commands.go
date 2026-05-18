package robot

import (
	"sync"

	v1 "github.com/antondeulia/c2-platform/backend/gen/v1"
)

type CommandRegistry struct {
	mu       sync.Mutex
	channels map[string]chan *v1.RobotCommand
}

func NewCommandRegistry() *CommandRegistry {
	return &CommandRegistry{
		channels: make(map[string]chan *v1.RobotCommand),
	}
}

func (r *CommandRegistry) Register(robotID string) chan *v1.RobotCommand {
	r.mu.Lock()
	defer r.mu.Unlock()

	ch := make(chan *v1.RobotCommand, 16)
	r.channels[robotID] = ch

	return ch
}

func (r *CommandRegistry) Unregister(robotID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.channels, robotID)
}

func (r *CommandRegistry) Send(robotID string, cmd *v1.RobotCommand) bool {
	r.mu.Lock()
	ch, ok := r.channels[robotID]
	r.mu.Unlock()

	if !ok {
		return false
	}

	select {
	case ch <- cmd:
		return true
	default:
		return false
	}
}
