package app

import (
	"net/http"
	"time"

	"github.com/antondeulia/c2-platform/backend/internal/robot"
	"github.com/antondeulia/c2-platform/backend/internal/server"
	"github.com/antondeulia/c2-platform/backend/internal/ws"
)

func Run() error {
	hub := ws.NewHub()

	robotState := robot.NewState()
	robotService := robot.NewService(hub, robotState)

	httpHandler := server.NewHTTPHandler(hub, robotService)

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 2)

	go func() {
		errCh <- server.ListenAndServeGRPC(":50051", robotService)
	}()

	go func() {
		errCh <- httpServer.ListenAndServe()
	}()

	return <-errCh
}
