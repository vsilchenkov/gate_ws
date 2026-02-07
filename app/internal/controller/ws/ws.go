package ws

import (
	"gate_ws/app/internal/models"
	"net/http"

	"github.com/gorilla/websocket"
)

type Upgrader struct {
	*websocket.Upgrader
}

func NewUpgrader() *Upgrader {

	up := &websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	return &Upgrader{
		Upgrader: up,
	}

}

func (u *Upgrader) Upgrade(w http.ResponseWriter, r *http.Request, responseHeader http.Header) (models.Conn, error) {
	return u.Upgrader.Upgrade(w, r, responseHeader)
}
