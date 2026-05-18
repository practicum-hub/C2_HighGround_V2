package server

import (
	"encoding/json"
	"net/http"
	"strings"

	v1 "github.com/antondeulia/c2-platform/backend/gen/v1"
	"github.com/antondeulia/c2-platform/backend/internal/robot"
	"github.com/antondeulia/c2-platform/backend/internal/ws"
	"github.com/google/uuid"
)

type velocityCommandRequest struct {
	LinearX  float64 `json:"linear_x"`
	AngularZ float64 `json:"angular_z"`
}

type goToGeoPointRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude"`
}

func NewHTTPHandler(hub *ws.Hub, robotService *robot.Service) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("/ws", NewWebSocketHandler(hub))

	mux.HandleFunc("/api/robots/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/api/robots/")
		parts := strings.Split(path, "/")

		if len(parts) != 3 || parts[1] != "commands" {
			http.NotFound(w, r)
			return
		}

		robotID := parts[0]
		if robotID == "" {
			http.Error(w, "missing robot id", http.StatusBadRequest)
			return
		}

		var cmd *v1.RobotCommand

		switch parts[2] {
		case "velocity":
			var req velocityCommandRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid json body", http.StatusBadRequest)
				return
			}

			cmd = &v1.RobotCommand{
				CommandId: uuid.NewString(),
				Command: &v1.RobotCommand_Velocity{
					Velocity: &v1.VelocityCommand{
						LinearX:  req.LinearX,
						AngularZ: req.AngularZ,
					},
				},
			}

		case "go-to-geo-point":
			var req goToGeoPointRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid json body", http.StatusBadRequest)
				return
			}

			cmd = &v1.RobotCommand{
				CommandId: uuid.NewString(),
				Command: &v1.RobotCommand_GoToGeoPoint{
					GoToGeoPoint: &v1.GoToGeoPoint{
						Latitude:  req.Latitude,
						Longitude: req.Longitude,
						Altitude:  req.Altitude,
					},
				},
			}

		default:
			http.NotFound(w, r)
			return
		}

		ok := robotService.SendCommand(robotID, cmd)
		if !ok {
			http.Error(w, "robot command stream not connected", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("accepted\n"))
	})

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:3000" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
