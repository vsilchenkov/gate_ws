package gate

import (
	"context"
	"gate_ws/app/internal/app"
	"gate_ws/app/internal/config"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/models"

	"github.com/vsilchenkov/logging"
)

type Gate struct {
	ctx    context.Context
	hub    models.Hub
	cacher caching.Cacher
	config *config.Config
	logger logging.Logger
}

func New(app app.App, hub models.Hub) *Gate {
	return &Gate{
		ctx:    app.Ctx,
		hub:    hub,
		cacher: app.Cacher,
		config: app.Config,
		logger: app.Logger}
}

func (g Gate) SendMessage(msg models.Msg) error {

	const op = "gate.Gate.SendMessage"

	g.hub.Broadcast(msg)
	g.logger.Debug("Sent message into hub",
		g.logger.Str("op", op))

	return nil
}
