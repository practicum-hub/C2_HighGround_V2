package server

import (
	"net/http"

	"github.com/antondeulia/c2-platform/backend/internal/ws"
)

func NewHTTPHandler(hub *ws.Hub) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("/ws", NewWebSocketHandler(hub))

	return mux
}
