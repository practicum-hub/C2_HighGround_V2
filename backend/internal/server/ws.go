package server

import (
	"net/http"

	"github.com/antondeulia/c2-platform/backend/internal/ws"
	"github.com/coder/websocket"
)

func NewWebSocketHandler(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)

		if err != nil {
			return
		}

		defer conn.Close(websocket.StatusNormalClosure, "Connection closed")

		hub.Add(conn)
		defer hub.Remove(conn)

		<-r.Context().Done()
	}
}
